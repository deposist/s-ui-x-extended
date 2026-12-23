package core

import (
	"reflect"
	"strings"

	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
	"github.com/sagernet/sing-box/schema"
	"github.com/sagernet/sing/common/json/badoption"
)

// The fork accepts XHTTP and mKCP in its transport decoder but omits them
// from DescribeSchema. Extend that definition before other options refer to it.
type panelOptions struct{}

func (panelOptions) DescribeSchema(b schema.Builder) (*schema.Node, error) {
	if _, err := (option.V2RayTransportOptions{}).DescribeSchema(transportBuilder{b}); err != nil {
		return nil, err
	}
	return (option.Options{}).DescribeSchema(b)
}

type transportBuilder struct{ schema.Builder }

func (b transportBuilder) Define(name string, build func() (*schema.Node, error)) (*schema.Node, error) {
	if name != "V2RayTransport" {
		return b.Builder.Define(name, build)
	}
	return b.Builder.Define(name, func() (*schema.Node, error) {
		node, err := build()
		if err != nil {
			return nil, err
		}
		kcp := schema.StrictObject()
		kcp.Properties.Put("type", &schema.Node{Const: C.V2RayTransportTypeKCP})
		kcp.Required = []string{"type"}
		if err := b.FlattenStruct(kcp, reflect.TypeFor[option.V2RayKCPOptions]()); err != nil {
			return nil, err
		}
		xhttp := schema.StrictObject()
		xhttp.Properties.Put("type", &schema.Node{Const: C.V2RayTransportTypeXHTTP})
		xhttp.Required = []string{"type", "x_padding_bytes"}
		if err := addXHTTPFields(b, xhttp, reflect.TypeFor[option.V2RayXHTTPOptions]()); err != nil {
			return nil, err
		}
		node.OneOf = append(node.OneOf, xhttp, kcp)
		return node, nil
	})
}

// XHTTP uses signed integer ranges with custom JSON decoding. The core
// schema generator only handles the unsigned WireGuard range type.
func addXHTTPFields(b schema.Builder, node *schema.Node, t reflect.Type) error {
	for f := range t.Fields() {
		key, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		ft := f.Type
		if ft.Kind() == reflect.Pointer {
			ft = ft.Elem()
		}
		var field *schema.Node
		var err error
		switch {
		case ft == reflect.TypeFor[option.V2RayXHTTPBaseOptions]():
			if err := addXHTTPFields(b, node, ft); err != nil {
				return err
			}
			continue
		case f.Anonymous:
			if err := b.FlattenStruct(node, ft); err != nil {
				return err
			}
			continue
		case key == "" || key == "-" || key == "cwnd" || key == "domain_strategy":
			// The transport ignores these two compatibility fields.
			continue
		case ft == reflect.TypeFor[badoption.Range[int]]():
			bounds := schema.StrictObject()
			if err := b.FlattenStruct(bounds, ft); err != nil {
				return err
			}
			field = schema.AnyOf(&schema.Node{Type: "string", Pattern: "^[0-9]+(-[0-9]+)?$"}, schema.IntegerNode(), bounds)
		case ft == reflect.TypeFor[option.V2RayXHTTPXmuxOptions](), ft == reflect.TypeFor[option.V2RayXHTTPDownloadOptions]():
			field = schema.StrictObject()
			err = addXHTTPFields(b, field, ft)
			if key == "download" {
				field.Required = []string{"x_padding_bytes"}
				// Session IDs are generated once on the main connection.
				field.Properties.Remove("session_id_table")
				field.Properties.Remove("session_id_length")
			}
		case key == "mode":
			field = schema.StringEnum("auto", "packet-up", "stream-up", "stream-one")
		case key == "congestion_controller":
			field = schema.StringEnum("bbr", "cubic", "reno")
		default:
			field, err = b.Describe(ft)
		}
		if err != nil {
			return err
		}
		node.Properties.Put(key, field)
	}
	return nil
}
