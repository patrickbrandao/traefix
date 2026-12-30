#!/usr/bin/env bash
# Compila os binários estáticos Linux (amd64 e arm64) do Traefix e do Infopage,
# empacota os tarballs da release e gera o arquivo de checksums SHA256.
#
# Uso:
#   scripts/traefix/release-binaries.sh v3.8.0-rc.3-traefix.6
#   TAG=v3.8.0-rc.3-traefix.6 OUT_DIR=dist/release scripts/traefix/release-binaries.sh
#   TAG=v3.8.0-rc.3-traefix.6 UPLOAD=1 scripts/traefix/release-binaries.sh
#
# Requer WebUI já compilada em webui/static/index.html antes da execução.
set -euo pipefail

ROOT_DIR="$(git rev-parse --show-toplevel)"
cd "${ROOT_DIR}"

TAG="${1:-${TAG:-$(git describe --tags --exact-match 2>/dev/null || git describe --tags --always)}}"
OUT_DIR="${OUT_DIR:-${ROOT_DIR}/dist/release}"
CODENAME="${CODENAME:-traefix}"
BUILD_DATE="${BUILD_DATE:-$(date -u '+%Y-%m-%d_%H:%M:%S')}"
UPLOAD="${UPLOAD:-0}"
REPO="${REPO:-patrickbrandao/traefix}"

if [[ -z "${TAG}" ]]; then
  echo "erro: informe a TAG da release (ex.: v3.8.0-rc.3-traefix.6)" >&2
  exit 1
fi

if [[ ! -f "${ROOT_DIR}/webui/static/index.html" ]]; then
  echo "erro: webui/static/index.html não encontrado; compile a WebUI antes de gerar os binários." >&2
  exit 1
fi

if [[ -x "${ROOT_DIR}/scripts/traefix/check-forks.sh" ]]; then
  "${ROOT_DIR}/scripts/traefix/check-forks.sh"
fi

if command -v sha256sum >/dev/null 2>&1; then
  SHA256_CMD=(sha256sum)
elif command -v shasum >/dev/null 2>&1; then
  SHA256_CMD=(shasum -a 256)
else
  echo "erro: sha256sum ou shasum não encontrado no PATH." >&2
  exit 1
fi

mkdir -p "${OUT_DIR}"
OUT_DIR="$(cd "${OUT_DIR}" && pwd -P)"

TMP_DIR="$(mktemp -d)"
trap 'rm -rf "${TMP_DIR}"' EXIT

verify_static_elf() {
  local bin_path="$1"
  if command -v file >/dev/null 2>&1; then
    local info
    info="$(file "${bin_path}")"
    echo "  -> ${info}"
    if [[ "${info}" != *"statically linked"* ]]; then
      echo "erro: binário não está linkado estaticamente: ${bin_path}" >&2
      exit 1
    fi
  fi
}

ARCHS=(amd64 arm64)
TRAEFIX_TARBALLS=()
INFOPAGE_TARBALLS=()

for arch in "${ARCHS[@]}"; do
  echo "==> Compilando traefix (linux/${arch}) para ${TAG}"
  stage_traefix="${TMP_DIR}/traefix_${arch}"
  mkdir -p "${stage_traefix}"

  CGO_ENABLED=0 GOOS=linux GOARCH="${arch}" go build -trimpath \
    -ldflags "-s -w \
      -X github.com/traefik/traefik/v3/pkg/version.Version=${TAG} \
      -X github.com/traefik/traefik/v3/pkg/version.Codename=${CODENAME} \
      -X github.com/traefik/traefik/v3/pkg/version.BuildDate=${BUILD_DATE}" \
    -o "${stage_traefix}/traefix" ./cmd/traefik

  chmod 0755 "${stage_traefix}/traefix"
  verify_static_elf "${stage_traefix}/traefix"
  cp "${ROOT_DIR}/LICENSE.md" "${ROOT_DIR}/NOTICE" "${stage_traefix}/"

  traefix_tar="traefix_${TAG}_linux_${arch}.tar.gz"
  COPYFILE_DISABLE=1 tar -czf "${OUT_DIR}/${traefix_tar}" -C "${stage_traefix}" traefix LICENSE.md NOTICE
  TRAEFIX_TARBALLS+=("${traefix_tar}")

  echo "==> Compilando infopage (linux/${arch}) para ${TAG}"
  stage_infopage="${TMP_DIR}/infopage_${arch}"
  mkdir -p "${stage_infopage}"

  (
    cd "${ROOT_DIR}/infopage"
    CGO_ENABLED=0 GOOS=linux GOARCH="${arch}" go build -trimpath \
      -ldflags "-s -w" \
      -o "${stage_infopage}/infopage" .
  )

  chmod 0755 "${stage_infopage}/infopage"
  verify_static_elf "${stage_infopage}/infopage"
  cp "${ROOT_DIR}/infopage/LICENSE" "${ROOT_DIR}/infopage/NOTICE" "${stage_infopage}/"

  infopage_tar="traefix-infopage_${TAG}_linux_${arch}.tar.gz"
  COPYFILE_DISABLE=1 tar -czf "${OUT_DIR}/${infopage_tar}" -C "${stage_infopage}" infopage LICENSE NOTICE
  INFOPAGE_TARBALLS+=("${infopage_tar}")
done

ALL_TARBALLS=("${TRAEFIX_TARBALLS[@]}" "${INFOPAGE_TARBALLS[@]}")
CHECKSUMS_FILE="traefix_${TAG}_checksums.txt"

echo "==> Gerando ${CHECKSUMS_FILE}"
(
  cd "${OUT_DIR}"
  "${SHA256_CMD[@]}" "${ALL_TARBALLS[@]}" > "${CHECKSUMS_FILE}"
)

echo "==> Artefatos gerados em ${OUT_DIR}:"
ls -lh "${OUT_DIR}/${CHECKSUMS_FILE}" "${ALL_TARBALLS[@]/#/${OUT_DIR}/}"
cat "${OUT_DIR}/${CHECKSUMS_FILE}"

if [[ "${UPLOAD}" == "1" ]]; then
  ASSETS=("${ALL_TARBALLS[@]/#/${OUT_DIR}/}" "${OUT_DIR}/${CHECKSUMS_FILE}")
  if gh release view "${TAG}" --repo "${REPO}" >/dev/null 2>&1; then
    echo "==> Anexando assets na release existente ${TAG} (${REPO})"
    gh release upload "${TAG}" "${ASSETS[@]}" --clobber --repo "${REPO}"
  else
    echo "==> Criando release ${TAG} (${REPO}) com assets"
    gh release create "${TAG}" "${ASSETS[@]}" \
      --repo "${REPO}" \
      --title "Traefix ${TAG}" \
      --latest \
      --generate-notes
  fi
fi
