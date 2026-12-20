// Package instagrammedia grants temporary read access to a single team JPEG.
package instagrammedia

import (
	"context"
	"encoding/json"
	"errors"
	"image/jpeg"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strings"
	"time"

	"git.f4mily.net/goloom/internal/domain"
	"git.f4mily.net/goloom/internal/netguard"
	"git.f4mily.net/goloom/internal/security"
)

const (
	PublicRequired = "instagram_public_media_required"
	PhotoRequired  = "instagram_photo_required"
	Path           = "/v1/instagram/photo"
)

type Library interface {
	GetMediaItemByID(context.Context, string, string) (domain.MediaItem, error)
}

type Delivery struct {
	base    string
	cipher  *security.Encrypter
	library Library
	path    func(string, string) (string, error)
	now     func() time.Time
}

type grant struct {
	Team, ID, Hash string
	Expires        int64
}

// New disables grants when the operator hasn't supplied a usable HTTPS origin.
func New(base, key string, library Library, path func(string, string) (string, error)) *Delivery {
	u, err := url.Parse(strings.TrimRight(base, "/"))
	if err != nil || u.Scheme != "https" || u.User != nil || u.Hostname() == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery || len(key) < 32 {
		return nil
	}
	host := strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
	if ip, err := netip.ParseAddr(host); err == nil {
		if !netguard.IsPublicAddr(ip) {
			return nil
		}
	} else if !strings.Contains(host, ".") || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return nil
	}
	cipher, err := security.NewEncrypter("instagram-photo-v1:" + key)
	if err != nil {
		return nil
	}
	return &Delivery{u.String(), cipher, library, path, time.Now}
}

// open checks the bytes, since the multipart MIME header is supplied by the uploader.
func (d *Delivery) open(ctx context.Context, team, id string) (domain.MediaItem, *os.File) {
	item, err := d.library.GetMediaItemByID(ctx, team, id)
	if err != nil || item.TeamID != team || item.ID != id || item.MimeType != "image/jpeg" || item.SizeBytes <= 0 || item.SizeBytes > 8<<20 {
		return item, nil
	}
	path, err := d.path(team, item.Sha256)
	if err != nil {
		return item, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return item, nil
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Size() != item.SizeBytes {
		f.Close()
		return item, nil
	}
	cfg, err := jpeg.DecodeConfig(f)
	if err != nil || cfg.Width*5 < cfg.Height*4 || cfg.Width*100 > cfg.Height*191 {
		f.Close()
		return item, nil
	}
	return item, f
}

func (d *Delivery) selectPhoto(ctx context.Context, team string, ids []string) (domain.MediaItem, string) {
	if d == nil {
		return domain.MediaItem{}, PublicRequired
	}
	if len(ids) != 1 {
		return domain.MediaItem{}, PhotoRequired
	}
	item, f := d.open(ctx, team, ids[0])
	if f == nil {
		return domain.MediaItem{}, PhotoRequired
	}
	f.Close()
	return item, ""
}

func (d *Delivery) Validate(ctx context.Context, team string, ids []string) string {
	_, code := d.selectPhoto(ctx, team, ids)
	return code
}

// URL runs only at execution time. Never persist or log its return value.
func (d *Delivery) URL(ctx context.Context, team string, ids []string) (string, error) {
	item, code := d.selectPhoto(ctx, team, ids)
	if code != "" {
		return "", errors.New(code)
	}
	payload, err := json.Marshal(grant{team, item.ID, item.Sha256, d.now().Add(10 * time.Minute).Unix()})
	if err != nil {
		return "", err
	}
	token, err := d.cipher.Encrypt(string(payload))
	if err != nil {
		return "", err
	}
	return d.base + Path + "?grant=" + url.QueryEscape(token), nil
}

func (d *Delivery) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	if d == nil || len(r.URL.RawQuery) > 2048 {
		http.NotFound(w, r)
		return
	}
	token := r.URL.Query().Get("grant")
	payload, err := d.cipher.Decrypt(token)
	var g grant
	if err != nil || json.Unmarshal([]byte(payload), &g) != nil || g.Expires <= d.now().Unix() {
		http.NotFound(w, r)
		return
	}
	item, f := d.open(r.Context(), g.Team, g.ID)
	if f == nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	if item.Sha256 != g.Hash {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeContent(w, r, "photo.jpg", time.Time{}, f)
}
