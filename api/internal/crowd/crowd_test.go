package crowd

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// sevenDays is a reply that ends the day before yesterday, as delayed data does.
func sevenDays(values ...string) string {
	points := make([]string, 0, len(values))
	for i, value := range values {
		date := time.Now().UTC().AddDate(0, 0, i-8).Format("2006-01-02")
		points = append(points, fmt.Sprintf(`{"date":%q,"value":%s}`, date, value))
	}
	return `{"success":true,"data":{"series":[` + strings.Join(points, ",") + `]}}`
}

func stub(t *testing.T, s *Service, handler http.HandlerFunc) *[]string {
	t.Helper()
	asked := &[]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "Bearer test-key", r.Header.Get("Authorization"))
		*asked = append(*asked, r.URL.RawQuery)
		handler(w, r)
	}))
	t.Cleanup(server.Close)
	s.BaseURL = server.URL
	return asked
}

func TestNewIsOffWithoutAKey(t *testing.T) {
	assert.Nil(t, New("  ", 7))
}

func TestLookupJoinsSevenDays(t *testing.T) {
	s := New("test-key", 0)
	asked := stub(t, s, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("kind") == "index" {
			fmt.Fprint(w, sevenDays("51", "null", "53", "54", "55", "56", "57"))
			return
		}
		fmt.Fprint(w, sevenDays("10", "20", "30", "40", "50", "60", "70"))
	})

	got := s.Lookup(context.Background(), "aapl", "stock")

	require.Len(t, got.Days, 7)
	assert.Empty(t, got.Message)
	assert.Equal(t, 70, *got.Days[6].Mentions)
	assert.Equal(t, 57, *got.Days[6].Sentiment)
	assert.Nil(t, got.Days[1].Sentiment)
	assert.Equal(t, "class=stock&days=7&identifier=AAPL&kind=mentions", (*asked)[0])

	s.Lookup(context.Background(), "AAPL", "option")
	assert.Len(t, *asked, 2, "the answer is kept")
}

func TestAssetsFor(t *testing.T) {
	for _, symbol := range []string{"BTC", "btc/usdt", "BTC-USD", "BTCUSDT"} {
		assert.Equal(t, []asset{{"crypto", "BTC"}}, assetsFor(symbol, "crypto"), symbol)
	}
	assert.Equal(t, []asset{{"stock", "SPY"}, {"etf", "SPY"}}, assetsFor("SPY", "stock"))
	for _, kind := range []string{"future", "forex", "cfd"} {
		assert.Empty(t, assetsFor("ES", kind), kind)
	}
}

func TestLookupTriesETFAfterStock(t *testing.T) {
	s := New("test-key", 7)
	stub(t, s, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("class") == "stock" {
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		fmt.Fprint(w, sevenDays("1", "2", "3", "4", "5", "6", "7"))
	})

	assert.Len(t, s.Lookup(context.Background(), "SPY", "stock").Days, 7)
}

func TestLookupExplainsRefusalsAndWaits(t *testing.T) {
	for _, test := range []struct {
		status, days int
		want         string
	}{
		{401, 7, "rejected the API key (HTTP 401)"},
		{403, 90, "did not allow 90 days with this key (HTTP 403). Lower ASSETFEED_DAYS"},
		{403, 7, "refused the request (HTTP 403)"},
		{429, 7, "request limit reached (HTTP 429)"},
	} {
		s := New("test-key", test.days)
		asked := stub(t, s, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(test.status) })
		clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		s.Now = func() time.Time { return clock }

		assert.Contains(t, s.Lookup(context.Background(), "BTC", "crypto").Message, test.want)
		assert.Contains(t, s.Lookup(context.Background(), "ETH", "crypto").Message, test.want)
		assert.Len(t, *asked, 1)

		clock = clock.Add(11 * time.Minute)
		s.Lookup(context.Background(), "ETH", "crypto")
		assert.Len(t, *asked, 2)
	}
}

func TestLookupSaysWhenThereIsNothing(t *testing.T) {
	s := New("test-key", 30)
	asked := stub(t, s, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnprocessableEntity) })

	assert.Equal(t, "AssetFeed has no figures for this symbol.", s.Lookup(context.Background(), "NOPE", "crypto").Message)
	assert.Contains(t, (*asked)[0], "days=30")
	assert.Equal(t, "No crowd data for this kind of instrument.", s.Lookup(context.Background(), "ES", "future").Message)
}
