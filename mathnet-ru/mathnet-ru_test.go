package mathnetru_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	mathnetru "github.com/tamnd/mathnet-ru-cli/mathnet-ru"
)

const fakeIssueHTML = `<html><body>
<a href="/eng/mzm14112">On the existence of a positive solution</a><br>
<a href="/eng/mzm13843">On consecutive factors</a><br>
<a href="/eng/other999">Should be skipped</a><br>
</body></html>`

func newTestClient(ts *httptest.Server) *mathnetru.Client {
	cfg := mathnetru.DefaultConfig()
	cfg.BaseURL = ts.URL
	cfg.Rate = 0
	return mathnetru.NewClient(cfg)
}

func TestArticles(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, fakeIssueHTML)
	}))
	defer ts.Close()

	c := newTestClient(ts)
	articles, err := c.Articles(context.Background(), "mzm", 2024, 116, 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(articles) < 2 {
		t.Fatalf("want >=2 articles, got %d", len(articles))
	}
	if articles[0].ID != "14112" {
		t.Errorf("ID = %q, want 14112", articles[0].ID)
	}
	if !strings.Contains(articles[0].Title, "existence") {
		t.Errorf("title = %q, want contains 'existence'", articles[0].Title)
	}
	if articles[0].Journal != "mzm" {
		t.Errorf("journal = %q, want mzm", articles[0].Journal)
	}
	if articles[0].Rank != 1 {
		t.Errorf("rank = %d, want 1", articles[0].Rank)
	}
}
