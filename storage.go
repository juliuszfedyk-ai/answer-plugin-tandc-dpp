// SPDX-License-Identifier: Apache-2.0

package tandc_dpp

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"time"

	"github.com/apache/answer/plugin"
)

// Document identifiers.
const (
	DocTandc = "tandc"
	DocDpp   = "dpp"
)

// KV storage groups.
const (
	groupMeta      = "meta"
	groupAgreement = "agreement"
)

// docOrder gives a stable ordering for API responses.
var docOrder = []string{DocTandc, DocDpp}

var docTitles = map[string]string{
	DocTandc: "Terms and Conditions",
	DocDpp:   "Data Privacy Policy",
}

func validDoc(doc string) bool {
	_, ok := docTitles[doc]
	return ok
}

func versionGroup(doc string) string {
	return "version_" + doc
}

// docMeta holds per-document state: whether agreement is required and the
// highest published version number (0 means nothing published yet).
type docMeta struct {
	Required bool `json:"required"`
	Latest   int  `json:"latest"`
}

// docVersion is a single immutable, published version of a document.
type docVersion struct {
	Version     int    `json:"version"`
	Markdown    string `json:"markdown"`
	PublishedAt int64  `json:"published_at"`
}

// userAgreement records the version of each document a user last agreed to.
type userAgreement struct {
	Tandc   int   `json:"tandc"`
	Dpp     int   `json:"dpp"`
	TandcAt int64 `json:"tandc_at"`
	DppAt   int64 `json:"dpp_at"`
}

func (a *userAgreement) versionFor(doc string) int {
	if doc == DocTandc {
		return a.Tandc
	}
	return a.Dpp
}

func (a *userAgreement) set(doc string, version int, at int64) {
	if doc == DocTandc {
		a.Tandc = version
		a.TandcAt = at
		return
	}
	a.Dpp = version
	a.DppAt = at
}

// --- meta ---

func (p *TandcDpp) getMeta(ctx context.Context, doc string) (docMeta, error) {
	m := docMeta{}
	raw, err := p.kv.Get(ctx, plugin.KVParams{Group: groupMeta, Key: doc})
	if err != nil {
		if err == plugin.ErrKVKeyNotFound {
			return m, nil
		}
		return m, err
	}
	_ = json.Unmarshal([]byte(raw), &m)
	return m, nil
}

func (p *TandcDpp) setMeta(ctx context.Context, doc string, m docMeta) error {
	b, err := json.Marshal(m)
	if err != nil {
		return err
	}
	return p.kv.Set(ctx, plugin.KVParams{Group: groupMeta, Key: doc, Value: string(b)})
}

// --- versions ---

func (p *TandcDpp) getVersion(ctx context.Context, doc string, version int) (docVersion, bool, error) {
	v := docVersion{}
	raw, err := p.kv.Get(ctx, plugin.KVParams{Group: versionGroup(doc), Key: strconv.Itoa(version)})
	if err != nil {
		if err == plugin.ErrKVKeyNotFound {
			return v, false, nil
		}
		return v, false, err
	}
	_ = json.Unmarshal([]byte(raw), &v)
	return v, true, nil
}

func (p *TandcDpp) listVersions(ctx context.Context, doc string) ([]docVersion, error) {
	items, err := p.kv.GetByGroup(ctx, plugin.KVParams{Group: versionGroup(doc), Page: 1, PageSize: 10000})
	if err != nil {
		if err == plugin.ErrKVGroupEmpty {
			return []docVersion{}, nil
		}
		return nil, err
	}
	versions := make([]docVersion, 0, len(items))
	for _, raw := range items {
		v := docVersion{}
		if json.Unmarshal([]byte(raw), &v) == nil {
			versions = append(versions, v)
		}
	}
	sort.Slice(versions, func(i, j int) bool { return versions[i].Version < versions[j].Version })
	return versions, nil
}

// publishVersion creates and publishes the next version of a document. The
// version number and the document's "latest" pointer are updated atomically.
// Published versions are never modified or removed.
func (p *TandcDpp) publishVersion(ctx context.Context, doc, markdown string) (docVersion, error) {
	var created docVersion
	err := p.kv.Tx(ctx, func(ctx context.Context, kv *plugin.KVOperator) error {
		m := docMeta{}
		raw, err := kv.Get(ctx, plugin.KVParams{Group: groupMeta, Key: doc})
		if err != nil && err != plugin.ErrKVKeyNotFound {
			return err
		}
		if err == nil {
			_ = json.Unmarshal([]byte(raw), &m)
		}

		next := m.Latest + 1
		created = docVersion{
			Version:     next,
			Markdown:    markdown,
			PublishedAt: time.Now().Unix(),
		}
		vb, err := json.Marshal(created)
		if err != nil {
			return err
		}
		if err := kv.Set(ctx, plugin.KVParams{Group: versionGroup(doc), Key: strconv.Itoa(next), Value: string(vb)}); err != nil {
			return err
		}

		m.Latest = next
		mb, err := json.Marshal(m)
		if err != nil {
			return err
		}
		return kv.Set(ctx, plugin.KVParams{Group: groupMeta, Key: doc, Value: string(mb)})
	})
	return created, err
}

// --- agreements ---

func (p *TandcDpp) getAgreement(ctx context.Context, userID string) (userAgreement, error) {
	a := userAgreement{}
	raw, err := p.kv.Get(ctx, plugin.KVParams{Group: groupAgreement, Key: userID})
	if err != nil {
		if err == plugin.ErrKVKeyNotFound {
			return a, nil
		}
		return a, err
	}
	_ = json.Unmarshal([]byte(raw), &a)
	return a, nil
}

func (p *TandcDpp) setAgreement(ctx context.Context, userID string, a userAgreement) error {
	b, err := json.Marshal(a)
	if err != nil {
		return err
	}
	return p.kv.Set(ctx, plugin.KVParams{Group: groupAgreement, Key: userID, Value: string(b)})
}
