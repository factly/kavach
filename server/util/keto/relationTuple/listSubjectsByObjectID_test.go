package keto

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"

	"github.com/spf13/viper"
)

// More members than fit on one Keto page are all listed, and a subject-set tuple is skipped.
func TestListSubjectsByObjectIDReadsEveryPage(t *testing.T) {
	const members, pageSize = 250, 100
	tuples := make([]TupleWithSubjectID, 0, members+1)
	for i := 1; i <= members; i++ {
		tuples = append(tuples, TupleWithSubjectID{SubjectID: strconv.Itoa(i)})
	}
	tuples = append(tuples, TupleWithSubjectID{SubjectSet: SubjectSet{Namespace: "organisations", Object: "org:9", Relation: "owner"}})

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if r.URL.Path != "/relation-tuples" || q.Get("object") != "org:1" || q.Get("namespace") != "organisations" {
			t.Errorf("unexpected request %s", r.URL)
		}
		start := 0
		if tok := q.Get("page_token"); tok != "" {
			start, _ = strconv.Atoi(tok)
		}
		end := start + pageSize
		if end > len(tuples) {
			end = len(tuples)
		}
		page := relationTuplesPage{Tuples: tuples[start:end]}
		if end < len(tuples) {
			page.NextPageToken = fmt.Sprint(end)
		}
		_ = json.NewEncoder(w).Encode(page)
	}))
	defer srv.Close()
	viper.Set("keto_read_api_url", srv.URL+"/")
	defer viper.Set("keto_read_api_url", "")

	got, err := ListSubjectsByObjectID("organisations", "", "org:1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != members {
		t.Fatalf("got %d subjects, want %d", len(got), members)
	}
	if got[0] != "1" || got[members-1] != strconv.Itoa(members) {
		t.Errorf("first/last = %s/%s, want 1/%d", got[0], got[members-1], members)
	}
}

func TestListSubjectsByObjectIDNeedsAnObject(t *testing.T) {
	if _, err := ListSubjectsByObjectID("organisations", "", ""); err == nil {
		t.Error("want an error for an empty object id")
	}
}
