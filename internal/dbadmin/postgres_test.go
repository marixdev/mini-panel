package dbadmin

import (
	"strings"
	"testing"
	"time"
)

type pgFake struct {
	sqls []string
	out  string
}

func (f *pgFake) Run(sql string) (string, error) {
	f.sqls = append(f.sqls, sql)
	return f.out, nil
}

func TestPostgresDatabaseIsOwnedByItsRoleAndClosedToOthers(t *testing.T) {
	f := &pgFake{out: "0\n"}
	a := PGAdmin{R: f}
	if err := a.Create("blog", "Abcdefghjkmn23"); err != nil {
		t.Fatal(err)
	}
	sql := strings.Join(f.sqls, "")
	for _, want := range []string{`CREATE ROLE "blog" LOGIN PASSWORD 'Abcdefghjkmn23';`, `OWNER "blog"`, `REVOKE ALL ON DATABASE "blog" FROM PUBLIC;`} {
		if !strings.Contains(sql, want) {
			t.Errorf("sql lacks %q:\n%s", want, sql)
		}
	}
	if err := a.Create(`x"; DROP`, "Abcdefghjkmn23"); err == nil {
		t.Error("a name with SQL in it must be refused")
	}
	if err := a.Create("blog", "short'pw"); err == nil {
		t.Error("a password with a quote must be refused")
	}
	f.out = "1\n"
	if err := a.Create("blog", "Abcdefghjkmn23"); err == nil {
		t.Error("an existing name must be refused")
	}
}

func TestPostgresTemporaryRoleExpiresAndActsAsTheOwner(t *testing.T) {
	f := &pgFake{out: "2\n"}
	a := PGAdmin{R: f}
	now := time.Unix(1_800_000_000, 0)
	u, err := a.CreateTemp("blog", now)
	if err != nil {
		t.Fatal(err)
	}
	if !ValidTempName(u.Name) || !u.Expires.Equal(now.Add(TempTTL)) {
		t.Errorf("%+v", u)
	}
	sql := f.sqls[len(f.sqls)-1]
	for _, want := range []string{"VALID UNTIL '2027-01-15 08:30:00+00'", "CONNECTION LIMIT 6", `IN ROLE "blog"`, "SET role = 'blog'"} {
		if !strings.Contains(sql, want) {
			t.Errorf("sql lacks %q:\n%s", want, sql)
		}
	}
	if err := a.DropTemp("blog"); err == nil {
		t.Error("only a temporary role may be dropped this way")
	}
	f.out = "pma_00000001_abcdefgh\npma_zzzzzzzz_abcdefgh\npma_x\nblog\n"
	got, _ := a.CleanTemp(now)
	if len(got) != 1 || got[0] != "pma_00000001_abcdefgh" {
		t.Errorf("only the expired temporary role goes; the one still valid, and names of another shape, stay: %v", got)
	}
}
