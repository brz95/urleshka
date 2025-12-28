package service

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
	"net/http"
)

type ShortenLinkReq struct {
	LongLink string `json:"long_link"`
}

type ShortLinkResp struct {
	ShortLink string `json:"short_link"`
}

type Service struct {
	db *pgx.Conn
}

func New(db *pgx.Conn) *Service {
	return &Service{db: db}
}

func (s *Service) CreateShortLinkHandle(c *gin.Context) {
	var req ShortenLinkReq
	c.ShouldBindJSON(&req)

	bytes := make([]byte, 6)
	_, err := rand.Read(bytes)

	if err != nil {
		c.String(http.StatusInternalServerError, "error getting a random string")
		return
	}

	shortEndPoint := base64.URLEncoding.EncodeToString(bytes)[:6]
	var resultShortLink string
	err = s.db.QueryRow(c, `
        INSERT INTO links (long_link, short_link)
        VALUES ($1, $2) 
        ON CONFLICT (long_link) 
        DO UPDATE SET short_link = links.short_link
        RETURNING short_link
    `, req.LongLink, shortEndPoint).Scan(&resultShortLink)

	if err != nil {
		fmt.Println(err)
		c.String(http.StatusInternalServerError, "error insert to db")
		return
	}

	c.JSON(http.StatusOK, ShortLinkResp{ShortLink: resultShortLink})
}

func (s *Service) ShortLinkRedirect(c *gin.Context) {
	shortLink := c.Param("link")

	var longLink string
	err := s.db.QueryRow(c, "SELECT long_link FROM links WHERE short_link = $1", shortLink).Scan(&longLink)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.String(http.StatusNotFound, "Такой записи в БД не существует")
			return
		}
		fmt.Printf("Ошибка при получении ссылки в БД: %v\n", err)
		c.String(http.StatusInternalServerError, "Ошибка получения ссылки из БД")
		return
	}

	_, err = s.db.Exec(c, "UPDATE links SET redirects_count = redirects_count + 1 WHERE long_link = $1", longLink)
	if err != nil {
		fmt.Printf("Ошибка в счетчике перехода ссылок: %v", err)
	}

	c.Redirect(http.StatusTemporaryRedirect, longLink)
}

func (s *Service) GetLinksAnalytics(c *gin.Context) {
	shortLink := c.Param("link")
	var redirectsCount int
	err := s.db.QueryRow(c, "SELECT redirects_count FROM links WHERE short_link = $1", shortLink).Scan(&redirectsCount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			c.String(http.StatusNotFound, "Не можем получить кол-во переходов по ссылке")
			return
		}
		c.String(http.StatusInternalServerError, "Ошибка при получении кол-ва переходов по ссылке")
		return
	}

	c.String(http.StatusOK, fmt.Sprintf("Кол-во переходов по ссылке %s: %d", shortLink, redirectsCount))
}
