// Package crowd reads daily mention counts and a 0-100 sentiment index for a
// traded symbol from the AssetFeed API. It is off unless a key is configured.
//
// Docs: https://assetfeed.com/market-data/api?utm_source=github&utm_medium=pr&utm_campaign=integrations&utm_content=TraderMemos
package crowd

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultBaseURL = "https://api.assetfeed.com/api/v2"
	defaultDays    = 7
	// keepFor is long because the figures are daily.
	keepFor = time.Hour
	// holdFor is how long a refused key, window or limit is not asked about again.
	holdFor = 10 * time.Minute
)

// windows are the API windows from 7 days up.
var windows = []int{7, 14, 30, 90, 180, 365}

// Day is one UTC day. A nil value means there were too few posts, not zero.
type Day struct {
	Date      string `json:"date"`
	Mentions  *int   `json:"mentions"`
	Sentiment *int   `json:"sentiment"`
}

// Result is what the trade page shows. Message explains an empty Days.
type Result struct {
	Days    []Day
	Message string
}

type entry struct {
	until  time.Time
	result Result
}

// Service asks the API and keeps the answers in memory.
type Service struct {
	apiKey  string
	days    int
	BaseURL string
	Client  *http.Client
	Now     func() time.Time

	mu    sync.Mutex
	cache map[string]entry
	held  entry
}

// New returns nil without a key, which turns the feature off.
func New(apiKey string, days int) *Service {
	apiKey = strings.TrimSpace(apiKey)
	if apiKey == "" {
		return nil
	}
	if !slices.Contains(windows, days) {
		days = defaultDays
	}
	return &Service{
		apiKey:  apiKey,
		days:    days,
		BaseURL: defaultBaseURL,
		Client:  &http.Client{Timeout: 10 * time.Second},
		Now:     time.Now,
		cache:   map[string]entry{},
	}
}

type asset struct{ class, identifier string }

// assetsFor lists the assets to try for a journal symbol. Futures, forex and
// CFD symbols are broker specific and are left out.
func assetsFor(symbol, instrumentType string) []asset {
	symbol = strings.ToUpper(strings.TrimSpace(symbol))
	switch instrumentType {
	case "stock", "option":
		// An option is filed under its underlying. The journal does not tell
		// funds from shares, so ETFs are tried second.
		return []asset{{"stock", symbol}, {"etf", symbol}}
	case "crypto":
		base, _, _ := strings.Cut(symbol, "/")
		base, _, _ = strings.Cut(base, "-")
		for _, quote := range []string{"USDT", "USDC", "USD"} {
			if trimmed := strings.TrimSuffix(base, quote); trimmed != "" && trimmed != base {
				base = trimmed
				break
			}
		}
		return []asset{{"crypto", base}}
	}
	return nil
}

var errUnknownAsset = errors.New("unknown asset")

type refusedError struct{ message string }

func (e refusedError) Error() string { return e.message }

// Lookup returns the latest days for a symbol.
func (s *Service) Lookup(ctx context.Context, symbol, instrumentType string) Result {
	candidates := assetsFor(symbol, instrumentType)
	if len(candidates) == 0 {
		return Result{Message: "No crowd data for this kind of instrument."}
	}

	key := candidates[0].class + ":" + candidates[0].identifier
	now := s.Now()

	s.mu.Lock()
	cached, found := s.cache[key]
	held := s.held
	s.mu.Unlock()
	if found && now.Before(cached.until) {
		return cached.result
	}
	if now.Before(held.until) {
		return held.result
	}

	for _, candidate := range candidates {
		days, err := s.fetch(ctx, candidate)
		if errors.Is(err, errUnknownAsset) {
			continue
		}
		var refused refusedError
		if errors.As(err, &refused) {
			result := Result{Message: refused.message}
			s.mu.Lock()
			s.held = entry{until: now.Add(holdFor), result: result}
			s.mu.Unlock()
			return result
		}
		if err != nil {
			return Result{Message: "AssetFeed could not be reached."}
		}
		return s.keep(key, now, Result{Days: days})
	}
	return s.keep(key, now, Result{Message: "AssetFeed has no figures for this symbol."})
}

func (s *Service) keep(key string, now time.Time, result Result) Result {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache[key] = entry{until: now.Add(keepFor), result: result}
	return result
}

type point struct {
	Date  string `json:"date"`
	Value *int   `json:"value"`
}

// fetch joins the mentions and index series of one asset, oldest day first.
func (s *Service) fetch(ctx context.Context, a asset) ([]Day, error) {
	mentions, errMentions := s.series(ctx, a, "mentions")
	if errMentions != nil && !errors.Is(errMentions, errUnknownAsset) {
		return nil, errMentions
	}
	index, errIndex := s.series(ctx, a, "index")
	if errIndex != nil && !errors.Is(errIndex, errUnknownAsset) {
		return nil, errIndex
	}

	byDate := map[string]*Day{}
	day := func(date string) *Day {
		if byDate[date] == nil {
			byDate[date] = &Day{Date: date}
		}
		return byDate[date]
	}
	for _, p := range mentions {
		day(p.Date).Mentions = p.Value
	}
	for _, p := range index {
		day(p.Date).Sentiment = p.Value
	}
	if len(byDate) == 0 {
		return nil, errUnknownAsset
	}

	days := make([]Day, 0, len(byDate))
	for _, d := range byDate {
		days = append(days, *d)
	}
	slices.SortFunc(days, func(a, b Day) int { return strings.Compare(a.Date, b.Date) })
	return days, nil
}

func (s *Service) series(ctx context.Context, a asset, kind string) ([]point, error) {
	query := url.Values{
		"class":      {a.class},
		"identifier": {a.identifier},
		"kind":       {kind},
		"days":       {strconv.Itoa(s.days)},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.BaseURL+"/get_chart_data?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+s.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := s.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return nil, refusedError{"AssetFeed rejected the API key (HTTP 401). Check ASSETFEED_API_KEY."}
	case resp.StatusCode == http.StatusForbidden && s.days > defaultDays:
		return nil, refusedError{fmt.Sprintf("AssetFeed did not allow %d days with this key (HTTP 403). Lower ASSETFEED_DAYS.", s.days)}
	case resp.StatusCode == http.StatusForbidden:
		return nil, refusedError{"AssetFeed refused the request (HTTP 403). Check ASSETFEED_API_KEY."}
	case resp.StatusCode == http.StatusTooManyRequests:
		return nil, refusedError{"AssetFeed request limit reached (HTTP 429)."}
	case resp.StatusCode == http.StatusUnprocessableEntity:
		// Nothing of this kind for the asset.
		return nil, errUnknownAsset
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("assetfeed: %s", resp.Status)
	}

	var body struct {
		Data struct {
			Series []point `json:"series"`
		} `json:"data"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return nil, fmt.Errorf("assetfeed: invalid response: %w", err)
	}
	return body.Data.Series, nil
}
