package user

import (
	"database/sql/driver"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/factly/kavach-server/action"
	"github.com/factly/kavach-server/test/profile"
	"github.com/factly/kavach-server/util/test"
	"github.com/gavv/httpexpect"
)

// sessionKID is the identity id in jsonStr's session.
const sessionKID = "cc2ab548-a743-4c25-a83a-34d19723df2d"

// sawKID records whether one of the UPDATE's arguments was the session's identity id.
type sawKID struct{ seen *bool }

func (a sawKID) Match(v driver.Value) bool {
	if v == sessionKID {
		*a.seen = true
	}
	return true
}

// A stored user without a kid, such as an imported account, gets the session's identity id on its next request.
func TestCheckerRecordsTheSessionKID(t *testing.T) {
	mock := test.SetupMockDB()
	server := httptest.NewServer(action.RegisterRoutes())
	defer server.Close()
	e := httpexpect.New(t, server.URL)

	mock.ExpectQuery(regexp.QuoteMeta(`SELECT * FROM "users"`)).
		WillReturnRows(sqlmock.NewRows(profile.UserCols).
			AddRow(1, time.Now(), time.Now(), nil, "test@factly.in", "", "Test", "User", nil, "", nil))

	seen := false
	args := make([]driver.Value, 0, 16)
	for i := 0; i < cap(args); i++ {
		args = append(args, sawKID{&seen})
	}
	mock.ExpectBegin()
	mock.ExpectExec(`UPDATE "users" SET`).WithArgs(args[:9]...).WillReturnResult(sqlmock.NewResult(1, 1))
	mock.ExpectCommit()

	e.POST(path).WithBytes(jsonStr).Expect().Status(http.StatusOK).
		JSON().Object().Value("header").Object().Value("X-User").Array().First().String().Equal("1")

	if !seen {
		t.Errorf("the update did not write the session's kid %s", sessionKID)
	}
	test.ExpectationsMet(t, mock)
}
