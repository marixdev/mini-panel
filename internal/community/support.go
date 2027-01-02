package community

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strconv"
)

const supportPath = "/api/mpn/v1/support/tickets"

var tidPattern = regexp.MustCompile(`^[1-9][0-9]{0,14}$`)

type Ticket struct {
	TID    string        `json:"tid"`
	Title  string        `json:"title"`
	Status string        `json:"status"`
	Locked bool          `json:"locked"`
	Posts  []SupportPost `json:"posts"`
}
type SupportPost struct {
	PID       string `json:"pid"`
	Content   string `json:"content"`
	Timestamp int64  `json:"timestamp"`
	BySupport bool   `json:"bySupport"`
}

func (c *Client) support(ctx context.Context, method, endpoint string, input, output any) error {
	c.mu.Lock()
	v, err := c.read()
	_, active := c.verified(v.Receipt, v.receiptProof())
	var token string
	if active {
		token = v.Receipt.Token
	}
	c.mu.Unlock()
	if err != nil || !active {
		return ErrUnavailable
	}
	var body io.Reader
	if input != nil {
		raw, e := json.Marshal(input)
		if e != nil {
			return ErrUnavailable
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.origin+supportPath+endpoint, body)
	if err != nil {
		return ErrUnavailable
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.http.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return ErrUnavailable
	}
	raw, err := io.ReadAll(io.LimitReader(res.Body, 1<<20+1))
	if err != nil || len(raw) > 1<<20 {
		return ErrUnavailable
	}
	if json.Unmarshal(raw, output) != nil {
		return ErrUnavailable
	}
	return nil
}
func (c *Client) Tickets(ctx context.Context, page int) ([]Ticket, error) {
	var result []Ticket
	if page < 0 || page > 1000 {
		return nil, ErrUnavailable
	}
	err := c.support(ctx, http.MethodGet, "?page="+strconv.Itoa(page), nil, &result)
	return result, err
}
func (c *Client) Ticket(ctx context.Context, tid string, page int) (Ticket, error) {
	var result Ticket
	if !tidPattern.MatchString(tid) || page < 0 || page > 1000 {
		return result, ErrUnavailable
	}
	err := c.support(ctx, http.MethodGet, "/"+tid+"?page="+strconv.Itoa(page), nil, &result)
	return result, err
}
func (c *Client) CreateTicket(ctx context.Context, title, content, requestID string) (string, error) {
	var result struct {
		TID string `json:"tid"`
	}
	if !hex32.MatchString(requestID) || len(title) == 0 || len(title) > 640 || len(content) == 0 || len(content) > 32000 {
		return "", ErrUnavailable
	}
	err := c.support(ctx, http.MethodPost, "", map[string]string{"title": title, "content": content, "requestId": requestID}, &result)
	if err != nil || !tidPattern.MatchString(result.TID) {
		return "", ErrUnavailable
	}
	return result.TID, nil
}
func (c *Client) ReplyTicket(ctx context.Context, tid, content string) error {
	if !tidPattern.MatchString(tid) || len(content) == 0 || len(content) > 32000 {
		return ErrUnavailable
	}
	var result struct {
		PID string `json:"pid"`
	}
	if err := c.support(ctx, http.MethodPost, "/"+tid+"/replies", map[string]string{"content": content}, &result); err != nil {
		return err
	}
	if !tidPattern.MatchString(result.PID) {
		return ErrUnavailable
	}
	return nil
}
