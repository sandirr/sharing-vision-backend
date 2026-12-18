package main

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

const testDatabase = "test_article"

var (
	testDB *sql.DB
	router *gin.Engine
)

// Test memakai MySQL asli di database terpisah, yang dihapus lagi setelah selesai.
func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	var err error
	if testDB, err = openDatabase(testDatabase); err != nil {
		log.Fatal(err)
	}
	router = newRouter(testDB)

	code := m.Run()
	if _, err := testDB.Exec("DROP DATABASE " + testDatabase); err != nil {
		log.Print(err)
	}
	os.Exit(code)
}

type fields map[string]any

func valid(changes fields) fields {
	article := fields{
		"title":    "Belajar Gin dari awal",
		"content":  strings.TrimSpace(strings.Repeat("Isi artikel. ", 20)),
		"category": "Golang",
		"status":   "publish",
	}
	maps.Copy(article, changes)
	return article
}

func request(t *testing.T, method, url string, body any) *httptest.ResponseRecorder {
	t.Helper()
	text, isText := body.(string)
	if !isText && body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		text = string(encoded)
	}
	response := httptest.NewRecorder()
	router.ServeHTTP(response, httptest.NewRequest(method, url, strings.NewReader(text)))
	return response
}

func expect(t *testing.T, response *httptest.ResponseRecorder, status int, body string) {
	t.Helper()
	if response.Code != status || (body != "" && response.Body.String() != body) {
		t.Errorf("dapat %d %s, seharusnya %d %s", response.Code, response.Body, status, body)
	}
}

func emptyTable(t *testing.T) {
	t.Helper()
	if _, err := testDB.Exec("TRUNCATE posts"); err != nil {
		t.Fatal(err)
	}
}

// add menyimpan article lewat API. Setelah emptyTable, id-nya berurutan dari 1.
func add(t *testing.T, changes fields) {
	t.Helper()
	expect(t, request(t, "POST", "/article/", valid(changes)), http.StatusCreated, "{}")
}

func listIDs(t *testing.T, url string) []int64 {
	t.Helper()
	response := request(t, "GET", url, nil)
	expect(t, response, http.StatusOK, "")
	var articles []SavedArticle
	if err := json.Unmarshal(response.Body.Bytes(), &articles); err != nil {
		t.Fatal(err)
	}
	ids := []int64{}
	for _, a := range articles {
		ids = append(ids, a.ID)
	}
	return ids
}

func TestColumnTypesMatchTheAssignment(t *testing.T) {
	rows, err := testDB.Query(
		`SELECT column_name, column_type FROM information_schema.columns
		WHERE table_schema = ? AND table_name = 'posts'`, testDatabase)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()

	columns := map[string]string{}
	for rows.Next() {
		var name, kind string
		if err := rows.Scan(&name, &kind); err != nil {
			t.Fatal(err)
		}
		columns[name] = kind
	}
	want := map[string]string{
		"id": "int", "title": "varchar(200)", "content": "text", "category": "varchar(100)",
		"created_date": "timestamp", "updated_date": "timestamp", "status": "varchar(100)",
	}
	if !reflect.DeepEqual(columns, want) {
		t.Errorf("dapat %v, seharusnya %v", columns, want)
	}
}

func TestMigrationsCanRunAgain(t *testing.T) {
	if err := runMigrations(testDatabase); err != nil {
		t.Error(err)
	}
}

func TestCreateAndGet(t *testing.T) {
	emptyTable(t)
	add(t, nil)

	response := request(t, "GET", "/article/1", nil)
	expect(t, response, http.StatusOK, "")
	var got fields
	json.Unmarshal(response.Body.Bytes(), &got)
	if want := valid(fields{"id": float64(1)}); !reflect.DeepEqual(got, want) {
		t.Errorf("dapat %v, seharusnya %v", got, want)
	}
}

func TestList(t *testing.T) {
	emptyTable(t)
	expect(t, request(t, "GET", "/article/10/0", nil), http.StatusOK, "[]")

	for _, status := range []string{"publish", "draft", "draft"} {
		add(t, fields{"status": status})
	}
	for url, want := range map[string][]int64{
		"/article/10/0":                  {3, 2, 1},
		"/article/2/1":                   {2, 1},
		"/article/0/0":                   {},
		"/article/1/0?status=draft":      {3},
		"/article/9223372036854775807/0": {3, 2, 1},
	} {
		if got := listIDs(t, url); !reflect.DeepEqual(got, want) {
			t.Errorf("%s: dapat %v, seharusnya %v", url, got, want)
		}
	}

	total := request(t, "GET", "/article/1/0?status=draft", nil).Header().Get("X-Total-Count")
	if total != "2" {
		t.Errorf("X-Total-Count: dapat %s, seharusnya 2", total)
	}
	for _, url := range []string{
		"/article/99999999999999999999/0", "/article/1/99999999999999999999",
		"/article/-1/0", "/article/a/b", "/article/1/0?status=ngawur",
	} {
		expect(t, request(t, "GET", url, nil), http.StatusBadRequest, "")
	}
}

func TestUpdate(t *testing.T) {
	for _, method := range []string{"POST", "PUT", "PATCH"} {
		t.Run(method, func(t *testing.T) {
			emptyTable(t)
			add(t, nil)
			changed := valid(fields{"status": "draft"})
			expect(t, request(t, method, "/article/1", changed), http.StatusOK, "{}")
			// Menyimpan isi yang sama sekali lagi bukan kesalahan.
			expect(t, request(t, method, "/article/1", changed), http.StatusOK, "{}")
			if got := listIDs(t, "/article/10/0?status=draft"); len(got) != 1 {
				t.Errorf("article tidak berubah menjadi draft")
			}
		})
	}
}

func TestDelete(t *testing.T) {
	emptyTable(t)
	add(t, nil)
	expect(t, request(t, "DELETE", "/article/1", nil), http.StatusNoContent, "")
	expect(t, request(t, "GET", "/article/1", nil), http.StatusNotFound, "")
}

func TestMissingArticle(t *testing.T) {
	emptyTable(t)
	for _, method := range []string{"GET", "PUT", "DELETE"} {
		for _, id := range []string{"999", "abc", "99999999999999999999"} {
			expect(t, request(t, method, "/article/"+id, valid(nil)), http.StatusNotFound, "")
		}
	}
}

func TestInvalidFieldsAreRejected(t *testing.T) {
	emptyTable(t)
	add(t, nil)
	cases := map[string][]any{
		"title":    {"", nil, strings.Repeat("x", 19), strings.Repeat("x", 201), strings.Repeat(" ", 30), 123},
		"content":  {"", nil, strings.Repeat("x", 199), strings.Repeat("é", 40_000), []string{"x"}},
		"category": {"", nil, "ab", strings.Repeat("x", 101)},
		"status":   {"", nil, "published", "Publish"},
	}
	for field, values := range cases {
		for _, value := range values {
			for _, target := range [][2]string{{"POST", "/article/"}, {"PUT", "/article/1"}} {
				t.Run(fmt.Sprintf("%s %s %.10v", target[0], field, value), func(t *testing.T) {
					response := request(t, target[0], target[1], valid(fields{field: value}))
					expect(t, response, http.StatusBadRequest, "")
					var got struct{ Errors fieldErrors }
					json.Unmarshal(response.Body.Bytes(), &got)
					if len(got.Errors) != 1 || len(got.Errors[field]) != 1 {
						t.Errorf("seharusnya hanya %s yang ditolak, dapat %s", field, response.Body)
					}
				})
			}
		}
	}
	if got := listIDs(t, "/article/10/0"); len(got) != 1 {
		t.Errorf("article yang ditolak ikut tersimpan: %v", got)
	}
}

func TestShortestAllowedValues(t *testing.T) {
	emptyTable(t)
	add(t, fields{
		"title": strings.Repeat("é", 20), "content": strings.Repeat("é", 200),
		"category": "abc", "status": "thrash",
	})
}

func TestUnreadableBody(t *testing.T) {
	for _, body := range []string{"", "{", "[]", `"teks"`, strings.Repeat("x", maxBodyBytes+1)} {
		expect(t, request(t, "POST", "/article/", body), http.StatusBadRequest, "")
	}
}
