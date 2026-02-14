package adapters

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/andybalholm/brotli"
	"golang.org/x/time/rate"
	"io"
	"net/http"
	"net/url"
	"user_items/internal/domain/item"
)

type SkinportConfig struct {
	BaseURL      string
	AppID        string
	Currency     string
	TradeAble    string
	ClientID     string
	ClientSecret string
}

type ItemsProviderSkinport struct {
	cfg     SkinportConfig
	client  *http.Client
	limiter *rate.Limiter
}

func NewItemsProviderSkinport(cfg SkinportConfig, client *http.Client) *ItemsProviderSkinport {
	l := rate.NewLimiter(rate.Limit(8.0/300.0), 8) // Respectively to https://docs.skinport.com/items doc

	return &ItemsProviderSkinport{
		cfg:     cfg,
		client:  client,
		limiter: l,
	}
}

const acceptEncodingHeader = "br"

func (ip *ItemsProviderSkinport) Get(c context.Context) (item.Items, error) {
	res := make(item.Items, 0)
	if err := ip.limiter.Wait(c); err != nil {
		return res, err
	}

	u, err := url.Parse(ip.cfg.BaseURL)
	if err != nil {
		return res, fmt.Errorf("invalid base url: %w", err)
	}

	// Config params
	q := u.Query()
	if ip.cfg.AppID != "" {
		q.Set("app_id", ip.cfg.AppID)
	}
	if ip.cfg.Currency != "" {
		q.Set("currency", ip.cfg.Currency)
	}
	if ip.cfg.TradeAble != "" {
		q.Set("tradable", ip.cfg.TradeAble)
	}
	u.RawQuery = q.Encode()

	req, _ := http.NewRequestWithContext(c, http.MethodGet, u.String(), nil)
	req.Header.Set("Accept-Encoding", acceptEncodingHeader)

	// Auth
	if ip.cfg.ClientID == "" || ip.cfg.ClientSecret == "" {
		return res, fmt.Errorf("missing skinport credentials")
	}
	req.SetBasicAuth(ip.cfg.ClientID, ip.cfg.ClientSecret)

	resp, err := ip.client.Do(req)
	if err != nil {
		return res, err
	}
	if resp.StatusCode != http.StatusOK {
		defer resp.Body.Close()
		b, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("skinport http %d: %s", resp.StatusCode, string(b))
	}

	res, err = decodeBody(resp)
	if err != nil {
		return res, err
	}

	return res, nil
}

func decodeBody(resp *http.Response) (item.Items, error) {
	defer resp.Body.Close()

	var reader io.Reader = resp.Body
	if resp.Header.Get("Content-Encoding") == "br" {
		reader = brotli.NewReader(resp.Body)
	}

	var items item.Items
	if err := json.NewDecoder(reader).Decode(&items); err != nil {
		return nil, fmt.Errorf("failed to decode skinport response: %w", err)
	}

	return items, nil
}
