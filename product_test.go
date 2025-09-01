package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/cucumber/godog"
	"github.com/gavv/httpexpect/v2"
)

var (
	e        *httpexpect.Expect
	ts       *httptest.Server
	response *httpexpect.Response
)

// resetState resets the state of the in-memory product map before each scenario.
func resetState(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
	productsMux.Lock()
	defer productsMux.Unlock()

	products = make(map[int]Product)
	nextID = 1
	return ctx, nil
}

// aProductWithIDAlreadyExists creates a product in the server's state for testing.
func aProductWithIDAlreadyExists(id int, name string, price float64) error {
	productsMux.Lock()
	defer productsMux.Unlock()

	products[id] = Product{ID: id, Name: name, Price: price}
	nextID = id + 1
	return nil
}

// iMakeAGETTo makes a GET request to a specific path.
func iMakeAGETTo(path string) error {
	response = e.GET(path).Expect()
	return nil
}

// iMakeAPOSTToWithTheBody makes a POST request with a JSON body.
func iMakeAPOSTToWithTheBody(path string, body *godog.DocString) error {
	response = e.POST(path).WithBytes([]byte(body.Content)).Expect()
	return nil
}

// iMakeAPUTToWithTheBody makes a PUT request with a JSON body.
func iMakeAPUTToWithTheBody(path string, body *godog.DocString) error {
	response = e.PUT(path).WithBytes([]byte(body.Content)).Expect()
	return nil
}

// iMakeADELETETo makes a DELETE request.
func iMakeADELETETo(path string) error {
	response = e.DELETE(path).Expect()
	return nil
}

// theStatusCodeShouldBe validates the HTTP status code of the last response.
func theStatusCodeShouldBe(status int) error {
	response.Status(status)
	return nil
}

// theJSONResponseShouldContain validates the JSON content of the last response.
func theJSONResponseShouldContain(expectedJSON *godog.DocString) error {
	response.JSON().Equal(json.RawMessage(expectedJSON.Content))
	return nil
}

// theJSONResponseShouldContainAListWithElements validates the number of elements in a JSON list.
func theJSONResponseShouldContainAListWithElements(count int) error {
	response.JSON().Array().Length().Equal(count)
	return nil
}

// theResponseBodyShouldBeEmpty validates that the response body is empty.
func theResponseBodyShouldBeEmpty() error {
	response.Body().Empty()
	return nil
}

// InitializeScenario registers the step definitions and per-scenario hooks.
func InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(resetState)

	ctx.Step(`^un producto con id (\d+) ya existe con el nombre "([^"]*)" y precio (\d+\.\d+)$`, aProductWithIDAlreadyExists)
	ctx.Step(`^hago un GET a "([^"]*)"$`, iMakeAGETTo)
	ctx.Step(`^hago un POST a "([^"]*)" con el cuerpo:$`, iMakeAPOSTToWithTheBody)
	ctx.Step(`^hago un PUT a "([^"]*)" con el cuerpo:$`, iMakeAPUTToWithTheBody)
	ctx.Step(`^hago un DELETE a "([^"]*)"$`, iMakeADELETETo)
	ctx.Step(`^el status code de la respuesta debería ser (\d+)$`, theStatusCodeShouldBe)
	ctx.Step(`^el JSON de la respuesta debería contener:$`, theJSONResponseShouldContain)
	ctx.Step(`^el JSON de la respuesta debería contener una lista con (\d+) elementos$`, theJSONResponseShouldContainAListWithElements)
	ctx.Step(`^el cuerpo de la respuesta debería estar vacío$`, theResponseBodyShouldBeEmpty)
}

// InitializeTestSuite sets up the test environment.
func InitializeTestSuite(ctx *godog.TestSuiteContext) {
	ctx.BeforeSuite(func() {
		ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/products" {
				handleProducts(w, r)
			} else if r.URL.Path == "/products/" || len(r.URL.Path) > len("/products/") {
				handleProduct(w, r)
			} else {
				http.NotFound(w, r)
			}
		}))
		e = httpexpect.New(&testing.T{}, ts.URL)
	})

	ctx.AfterSuite(func() {
		ts.Close()
	})
}

// TestMain runs the Godog tests.
func TestMain(m *testing.M) {
	status := godog.TestSuite{
		Name:                 "Product API Suite",
		ScenarioInitializer:  InitializeScenario,
		TestSuiteInitializer: InitializeTestSuite,
	}.Run()

	if st := m.Run(); st > status {
		status = st
	}
	os.Exit(status)
}
