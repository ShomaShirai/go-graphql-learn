package graph

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/99designs/gqlgen/graphql/handler"
)

func TestGraphQLQueriesAndMutation(t *testing.T) {
	srv := handler.NewDefaultServer(NewExecutableSchema(Config{Resolvers: &Resolver{}}))

	body := postGraphQL(t, srv, `query {
		todos {
			id
			text
			done
			user {
				id
				name
			}
		}
		user(id: "1") {
			id
			name
		}
	}`)

	assertContains(t, body, `"text":"Learn GraphQL basics"`)
	assertContains(t, body, `"name":"Taro"`)

	body = postGraphQL(t, srv, `mutation {
		createTodo(input: { text: "Run gqlgen resolver", userId: "2" }) {
			id
			text
			done
			user {
				id
				name
			}
		}
	}`)

	assertContains(t, body, `"text":"Run gqlgen resolver"`)
	assertContains(t, body, `"done":false`)
	assertContains(t, body, `"name":"Hanako"`)
}

func postGraphQL(t *testing.T, handler http.Handler, query string) string {
	t.Helper()

	body := strings.NewReplacer("\n", " ", "\t", " ").Replace(query)
	payload, err := json.Marshal(map[string]string{"query": body})
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/query", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}
	return rec.Body.String()
}

func assertContains(t *testing.T, body string, want string) {
	t.Helper()

	if !strings.Contains(body, want) {
		t.Fatalf("expected response to contain %s, got %s", want, body)
	}
}
