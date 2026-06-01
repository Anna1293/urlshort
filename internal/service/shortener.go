package service

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strings"

	"github.com/Anna1293/urlshort/internal/codec"
	"github.com/Anna1293/urlshort/internal/model"
	"github.com/Anna1293/urlshort/internal/repository"
)

var ErrInvalidURL = errors.New("invalid url")

type Shortener struct {
	store    *repository.Postgres
	cache    *repository.Cache
	baseURL  string
	codeSize int
}

func New(store *repository.Postgres, cache *repository.Cache, baseURL string) *Shortener {
	return &Shortener{
		store:    store,
		cache:    cache,
		baseURL:  strings.TrimRight(baseURL, "/"),
		codeSize: 7,
	}
}

func (s *Shortener) Create(ctx context.Context, rawURL string) (*model.Link, error) {
	normalized, err := normalizeURL(rawURL)
	if err != nil {
		return nil, err
	}

	var code string
	for i := 0; i < 5; i++ {
		code, err = codec.NewCode(s.codeSize)
		if err != nil {
			return nil, err
		}
		exists, err := s.store.ExistsCode(ctx, code)
		if err != nil {
			return nil, err
		}
		if !exists {
			break
		}
		code = ""
	}
	if code == "" {
		return nil, fmt.Errorf("could not generate unique code")
	}

	link, err := s.store.Create(ctx, code, normalized)
	if err != nil {
		return nil, err
	}
	_ = s.cache.Set(ctx, code, normalized)

	link.ShortURL = s.shortURL(code)
	return link, nil
}

func (s *Shortener) Get(ctx context.Context, code string) (*model.Link, error) {
	link, err := s.store.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	link.ShortURL = s.shortURL(code)
	return link, nil
}

func (s *Shortener) Resolve(ctx context.Context, code string) (string, error) {
	if original, ok, err := s.cache.Get(ctx, code); err != nil {
		return "", err
	} else if ok {
		go func() { _ = s.store.IncrementClicks(context.Background(), code) }()
		return original, nil
	}

	link, err := s.store.GetByCode(ctx, code)
	if err != nil {
		return "", err
	}
	_ = s.cache.Set(ctx, code, link.OriginalURL)
	_ = s.store.IncrementClicks(ctx, code)
	return link.OriginalURL, nil
}

func (s *Shortener) shortURL(code string) string {
	return s.baseURL + "/" + code
}

func normalizeURL(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", ErrInvalidURL
	}
	if !strings.Contains(raw, "://") {
		raw = "https://" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return "", ErrInvalidURL
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return "", ErrInvalidURL
	}
	if strings.HasPrefix(u.Host, ".") {
		return "", ErrInvalidURL
	}
	host := u.Hostname()
	if host == "" {
		return "", ErrInvalidURL
	}
	if !strings.Contains(host, ".") && host != "localhost" {
		if ip := net.ParseIP(host); ip == nil {
			return "", ErrInvalidURL
		}
	}
	return u.String(), nil
}
