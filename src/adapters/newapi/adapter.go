package newapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"quotta/src/core"
)

type Adapter struct {
	baseURL string
	token   string
	userID  string
	client  *http.Client
}

func New(baseURL, token, userID string) *Adapter {
	return &Adapter{
		baseURL: strings.TrimRight(baseURL, "/"),
		token:   token,
		userID:  userID,
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (a *Adapter) Fetch(ctx context.Context) (core.NormalizedSnapshot, error) {
	endpoint, err := url.JoinPath(a.baseURL, "/v1/quota")
	if err != nil {
		return core.NormalizedSnapshot{}, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return core.NormalizedSnapshot{}, err
	}
	req.Header.Set("Authorization", "Bearer "+a.token)
	req.Header.Set("new-api-user", a.userID)

	resp, err := a.client.Do(req)
	if err != nil {
		return core.NormalizedSnapshot{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		body, _ := io.ReadAll(resp.Body)
		return core.NormalizedSnapshot{}, fmt.Errorf("new-api request failed: %s: %s", resp.Status, strings.TrimSpace(string(body)))
	}

	var payload newAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return core.NormalizedSnapshot{}, err
	}

	return core.NormalizedSnapshot{
		ProviderID:  "new-api",
		CollectedAt: payload.CollectedAt(),
		Rows:        payload.Rows(),
	}, nil
}

type newAPIResponse struct {
	Total  *quotaShape  `json:"total"`
	Groups []quotaShape `json:"groups"`
	Items  []quotaShape `json:"items"`
	RowsIn []quotaShape `json:"rows"`
	Time   string       `json:"collectedAt"`
}

type quotaShape struct {
	Name    string `json:"name"`
	Used    int64  `json:"used"`
	Limit   int64  `json:"limit"`
	ResetAt string `json:"resetAt"`
}

func (r newAPIResponse) CollectedAt() time.Time {
	if r.Time == "" {
		return time.Unix(0, 0).UTC()
	}
	parsed, err := time.Parse(time.RFC3339, r.Time)
	if err != nil {
		return time.Unix(0, 0).UTC()
	}
	return parsed.UTC()
}

func (r newAPIResponse) Rows() []core.QuotaRow {
	if r.Total != nil {
		return []core.QuotaRow{r.Total.toRow("total")}
	}

	shapes := r.Groups
	if len(shapes) == 0 {
		shapes = r.Items
	}
	if len(shapes) == 0 {
		shapes = r.RowsIn
	}

	rows := make([]core.QuotaRow, 0, len(shapes))
	for _, shape := range shapes {
		rows = append(rows, shape.toRow(shape.Name))
	}
	return rows
}

func (q quotaShape) toRow(defaultName string) core.QuotaRow {
	name := q.Name
	if name == "" {
		name = defaultName
	}
	return core.QuotaRow{
		Name:  name,
		Used:  q.Used,
		Limit: q.Limit,
		Reset: parseResetAt(q.ResetAt),
	}
}

func parseResetAt(raw string) time.Time {
	if raw == "" {
		return time.Time{}
	}
	parsed, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return time.Time{}
	}
	return parsed.UTC()
}
