// SPDX-License-Identifier: Apache-2.0

// Package tandc_dpp implements an Apache Answer plugin that requires users to
// agree to the latest published version of the Terms & Conditions and the Data
// Privacy Policy documents.
//
// The plugin is composed of:
//   - a backend (this Go module) that implements plugin.Agent (HTTP routes) and
//     plugin.KVStorage (persistence for document versions and per-user
//     agreements), and
//   - a frontend (see index.ts / Component.tsx / gate.tsx) that provides an
//     admin management page and a post-login blocking gate.
package tandc_dpp

import (
	"embed"

	"github.com/apache/answer-plugins/util"
	"github.com/apache/answer/plugin"

	"github.com/juliuszfedyk-ai/answer-plugin-tandc-dpp/i18n"
)

//go:embed info.yaml
var Info embed.FS

// Compile-time checks that the plugin satisfies the interfaces it relies on.
var (
	_ plugin.Base      = (*TandcDpp)(nil)
	_ plugin.Agent     = (*TandcDpp)(nil)
	_ plugin.KVStorage = (*TandcDpp)(nil)
)

// TandcDpp is the single plugin instance. It satisfies plugin.Base,
// plugin.Agent and plugin.KVStorage.
type TandcDpp struct {
	kv *plugin.KVOperator
}

func init() {
	plugin.Register(&TandcDpp{})
}

// Info implements plugin.Base.
func (p *TandcDpp) Info() plugin.Info {
	info := &util.Info{}
	info.GetInfo(Info)

	return plugin.Info{
		Name:        plugin.MakeTranslator(i18n.InfoName),
		SlugName:    info.SlugName,
		Description: plugin.MakeTranslator(i18n.InfoDescription),
		Author:      info.Author,
		Version:     info.Version,
		Link:        info.Link,
	}
}

// SetOperator implements plugin.KVStorage. Core calls this once at startup with
// a live, slug-scoped key-value operator. Caching is disabled so that the
// (irreversible) publish flow always reads a fresh "latest version" value.
func (p *TandcDpp) SetOperator(operator *plugin.KVOperator) {
	operator.Option(plugin.WithCacheTTL(-1))
	p.kv = operator
}
