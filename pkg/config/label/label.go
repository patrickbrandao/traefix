// Package label implements the decoding and encoding between flat labels and a typed Configuration.
package label

import (
	"github.com/traefik/paerser/parser"
	"github.com/traefik/traefik/v3/pkg/config/dynamic"
)

// DecodeConfiguration converts the labels to a configuration using the default label prefixes.
func DecodeConfiguration(labels map[string]string) (*dynamic.Configuration, error) {
	return DecodeConfigurationWithPrefixes(labels, nil)
}

// DecodeConfigurationWithPrefixes converts the labels to a configuration using the given label prefixes.
func DecodeConfigurationWithPrefixes(labels map[string]string, prefixes []string) (*dynamic.Configuration, error) {
	conf := &dynamic.Configuration{
		HTTP: &dynamic.HTTPConfiguration{},
		TCP:  &dynamic.TCPConfiguration{},
		UDP:  &dynamic.UDPConfiguration{},
		TLS:  &dynamic.TLSConfiguration{},
	}

	filters := []string{"traefik.http", "traefik.tcp", "traefik.udp", "traefik.tls.stores.default"}
	normalized := normalizeLabels(labels, prefixes, filters)

	// When decoding the TLS configuration we are making sure that only the default TLS store can be configured.
	err := parser.Decode(normalized, conf, parser.DefaultRootName, filters...)
	if err != nil {
		return nil, err
	}

	return conf, nil
}

// EncodeConfiguration converts a configuration to labels.
func EncodeConfiguration(conf *dynamic.Configuration) (map[string]string, error) {
	return parser.Encode(conf, parser.DefaultRootName)
}

// Decode converts the labels to an element using the default label prefixes.
// labels -> [ node -> node + metadata (type) ] -> element (node).
func Decode(labels map[string]string, element any, filters ...string) error {
	return DecodeWithPrefixes(labels, element, nil, filters...)
}

// DecodeWithPrefixes converts the labels to an element using the given label prefixes.
func DecodeWithPrefixes(labels map[string]string, element any, prefixes []string, filters ...string) error {
	normalized := normalizeLabels(labels, prefixes, filters)
	return parser.Decode(normalized, element, parser.DefaultRootName, filters...)
}
