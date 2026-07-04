// SPDX-License-Identifier: Apache-2.0

package tandc_dpp

import (
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

// ctxUUIDKey is the gin context key under which core stores the logged-in
// user's cache info (see internal/base/middleware/auth.go in Apache Answer).
// The plugin package does not export a helper to read it, so we round-trip the
// value through JSON to extract the user id.
const ctxUUIDKey = "ctxUuidKey"

func currentUserID(ctx *gin.Context) string {
	v, ok := ctx.Get(ctxUUIDKey)
	if !ok || v == nil {
		return ""
	}
	b, err := json.Marshal(v)
	if err != nil {
		return ""
	}
	var u struct {
		UserID string `json:"user_id"`
	}
	if json.Unmarshal(b, &u) != nil {
		return ""
	}
	return u.UserID
}

// RegisterUnAuthRouter implements plugin.Agent. Mounted under /answer/api/v1.
func (p *TandcDpp) RegisterUnAuthRouter(r *gin.RouterGroup) {
	r.GET("/plugin/tandc_dpp/documents", p.handlePublicDocuments)
}

// RegisterAuthUserRouter implements plugin.Agent. Mounted under /answer/api/v1
// with a middleware that requires a logged-in, available account.
func (p *TandcDpp) RegisterAuthUserRouter(r *gin.RouterGroup) {
	r.GET("/plugin/tandc_dpp/pending", p.handlePending)
	r.POST("/plugin/tandc_dpp/accept", p.handleAccept)
}

// RegisterAuthAdminRouter implements plugin.Agent. Mounted under
// /answer/admin/api with a middleware that requires an administrator.
func (p *TandcDpp) RegisterAuthAdminRouter(r *gin.RouterGroup) {
	g := r.Group("/plugin/tandc_dpp/admin")
	g.GET("/documents", p.handleAdminDocuments)
	g.POST("/documents/:doc/required", p.handleAdminRequired)
	g.POST("/documents/:doc/versions", p.handleAdminPublish)
}

func (p *TandcDpp) ready(ctx *gin.Context) bool {
	if p.kv == nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": "storage is not initialised"})
		return false
	}
	return true
}

// --- public ---

type publicDoc struct {
	Doc         string `json:"doc"`
	Title       string `json:"title"`
	Required    bool   `json:"required"`
	Version     int    `json:"version"`
	Markdown    string `json:"markdown"`
	PublishedAt int64  `json:"published_at"`
}

func (p *TandcDpp) handlePublicDocuments(ctx *gin.Context) {
	if !p.ready(ctx) {
		return
	}
	c := ctx.Request.Context()
	out := make([]publicDoc, 0, len(docOrder))
	for _, doc := range docOrder {
		m, err := p.getMeta(c, doc)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		if m.Latest == 0 {
			continue
		}
		v, ok, err := p.getVersion(c, doc, m.Latest)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		if !ok {
			continue
		}
		out = append(out, publicDoc{
			Doc:         doc,
			Title:       docTitles[doc],
			Required:    m.Required,
			Version:     v.Version,
			Markdown:    v.Markdown,
			PublishedAt: v.PublishedAt,
		})
	}
	ctx.JSON(http.StatusOK, gin.H{"documents": out})
}

// --- user gate ---

type pendingDoc struct {
	Doc      string `json:"doc"`
	Title    string `json:"title"`
	Version  int    `json:"version"`
	Markdown string `json:"markdown"`
}

func (p *TandcDpp) handlePending(ctx *gin.Context) {
	if !p.ready(ctx) {
		return
	}
	userID := currentUserID(ctx)
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	c := ctx.Request.Context()
	ag, err := p.getAgreement(c, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}

	out := make([]pendingDoc, 0, len(docOrder))
	for _, doc := range docOrder {
		m, err := p.getMeta(c, doc)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		if !m.Required || m.Latest == 0 {
			continue
		}
		if ag.versionFor(doc) >= m.Latest {
			continue
		}
		v, ok, err := p.getVersion(c, doc, m.Latest)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		if !ok {
			continue
		}
		out = append(out, pendingDoc{Doc: doc, Title: docTitles[doc], Version: v.Version, Markdown: v.Markdown})
	}
	ctx.JSON(http.StatusOK, gin.H{"documents": out})
}

type acceptReq struct {
	Documents []string `json:"documents"`
}

func (p *TandcDpp) handleAccept(ctx *gin.Context) {
	if !p.ready(ctx) {
		return
	}
	userID := currentUserID(ctx)
	if userID == "" {
		ctx.JSON(http.StatusUnauthorized, gin.H{"message": "unauthorized"})
		return
	}
	c := ctx.Request.Context()

	var req acceptReq
	_ = ctx.ShouldBindJSON(&req)
	targets := req.Documents
	if len(targets) == 0 {
		targets = docOrder
	}

	ag, err := p.getAgreement(c, userID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	now := time.Now().Unix()
	for _, doc := range targets {
		if !validDoc(doc) {
			continue
		}
		m, err := p.getMeta(c, doc)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		if m.Latest == 0 {
			continue
		}
		// Always record agreement to the current latest version.
		ag.set(doc, m.Latest, now)
	}
	if err := p.setAgreement(c, userID, ag); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"success": true})
}

// --- admin ---

type adminDoc struct {
	Doc      string       `json:"doc"`
	Title    string       `json:"title"`
	Required bool         `json:"required"`
	Latest   int          `json:"latest"`
	Versions []docVersion `json:"versions"`
}

func (p *TandcDpp) handleAdminDocuments(ctx *gin.Context) {
	if !p.ready(ctx) {
		return
	}
	c := ctx.Request.Context()
	out := make([]adminDoc, 0, len(docOrder))
	for _, doc := range docOrder {
		m, err := p.getMeta(c, doc)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		versions, err := p.listVersions(c, doc)
		if err != nil {
			ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
			return
		}
		out = append(out, adminDoc{
			Doc:      doc,
			Title:    docTitles[doc],
			Required: m.Required,
			Latest:   m.Latest,
			Versions: versions,
		})
	}
	ctx.JSON(http.StatusOK, gin.H{"documents": out})
}

type requiredReq struct {
	Required bool `json:"required"`
}

func (p *TandcDpp) handleAdminRequired(ctx *gin.Context) {
	if !p.ready(ctx) {
		return
	}
	doc := ctx.Param("doc")
	if !validDoc(doc) {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid document"})
		return
	}
	var req requiredReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}
	c := ctx.Request.Context()
	m, err := p.getMeta(c, doc)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	m.Required = req.Required
	if err := p.setMeta(c, doc, m); err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"doc": doc, "required": m.Required, "latest": m.Latest})
}

type publishReq struct {
	Markdown string `json:"markdown"`
}

func (p *TandcDpp) handleAdminPublish(ctx *gin.Context) {
	if !p.ready(ctx) {
		return
	}
	doc := ctx.Param("doc")
	if !validDoc(doc) {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid document"})
		return
	}
	var req publishReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "invalid request body"})
		return
	}
	if strings.TrimSpace(req.Markdown) == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "document content is empty"})
		return
	}
	c := ctx.Request.Context()
	v, err := p.publishVersion(c, doc, req.Markdown)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"version": v})
}
