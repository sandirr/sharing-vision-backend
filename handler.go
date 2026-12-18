package main

import (
	"database/sql"
	"errors"
	"log"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

const maxBodyBytes = 1 << 20 // 1 MB, jauh di atas batas isi article

type articleHandler struct {
	store articleStore
}

func newRouter(db *sql.DB) *gin.Engine {
	h := articleHandler{store: articleStore{db: db}}

	router := gin.Default()
	router.SetTrustedProxies(nil)

	router.POST("/article/", h.create)
	// Segmen pertama adalah <limit>. Namanya harus sama dengan rute /article/:id di bawah,
	// karena Gin tidak mengizinkan dua nama parameter di posisi yang sama.
	router.GET("/article/:id/:offset", h.list)
	router.GET("/article/:id", h.get)
	router.POST("/article/:id", h.update)
	router.PUT("/article/:id", h.update)
	router.PATCH("/article/:id", h.update)
	router.DELETE("/article/:id", h.delete)
	return router
}

func (h articleHandler) create(c *gin.Context) {
	article, ok := readArticle(c)
	if !ok {
		return
	}
	if err := h.store.create(article); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusCreated, gin.H{})
}

func (h articleHandler) list(c *gin.Context) {
	limit, limitErr := parseNumber(c.Param("id"))
	offset, offsetErr := parseNumber(c.Param("offset"))
	if limitErr != nil || offsetErr != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Limit dan offset harus berupa angka yang wajar."})
		return
	}

	status, filtered := c.GetQuery("status")
	if filtered && status != "publish" && status != "draft" && status != "thrash" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Status tidak dikenal."})
		return
	}

	articles, total, err := h.store.list(status, limit, offset)
	if err != nil {
		respondError(c, err)
		return
	}
	// Lewat header, supaya isi response tetap berupa list seperti yang diminta soal.
	c.Header("X-Total-Count", strconv.Itoa(total))
	c.JSON(http.StatusOK, articles)
}

func (h articleHandler) get(c *gin.Context) {
	id, err := parseNumber(c.Param("id"))
	if err != nil {
		respondError(c, errNotFound)
		return
	}
	article, err := h.store.get(id)
	if err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, article)
}

func (h articleHandler) update(c *gin.Context) {
	id, err := parseNumber(c.Param("id"))
	if err != nil {
		respondError(c, errNotFound)
		return
	}
	article, ok := readArticle(c)
	if !ok {
		return
	}
	if err := h.store.update(id, article); err != nil {
		respondError(c, err)
		return
	}
	c.JSON(http.StatusOK, gin.H{})
}

func (h articleHandler) delete(c *gin.Context) {
	id, err := parseNumber(c.Param("id"))
	if err != nil {
		respondError(c, errNotFound)
		return
	}
	if err := h.store.delete(id); err != nil {
		respondError(c, err)
		return
	}
	c.Status(http.StatusNoContent)
}

// readArticle membaca article dari body. Kalau tidak valid, response 400 sudah dikirim
// dan hasil keduanya false.
func readArticle(c *gin.Context) (Article, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBodyBytes)
	body, err := c.GetRawData()
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Body tidak bisa dibaca atau terlalu besar."})
		return Article{}, false
	}

	article, problems, err := parseArticle(body)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Body harus berupa objek JSON yang valid."})
		return Article{}, false
	}
	if len(problems) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{"errors": problems})
		return Article{}, false
	}
	return article, true
}

// parseNumber hanya menerima bilangan bulat positif yang masih muat di BIGINT MySQL.
func parseNumber(text string) (uint64, error) {
	return strconv.ParseUint(text, 10, 63)
}

func respondError(c *gin.Context, err error) {
	if errors.Is(err, errNotFound) {
		c.JSON(http.StatusNotFound, gin.H{"error": "Article tidak ditemukan."})
		return
	}
	log.Printf("%s %s: %v", c.Request.Method, c.Request.URL.Path, err)
	c.JSON(http.StatusInternalServerError, gin.H{"error": "Terjadi kesalahan di server."})
}
