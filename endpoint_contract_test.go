package hyblock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
)

type endpointContract struct {
	Method         string
	Path           string
	RequestPath    string
	DocURL         string
	ResponseSchema string
	Deprecated     bool
	Decommissioned bool
	Params         []struct {
		Name     string
		Required bool
		Example  string
	}
}

func loadEndpointContracts(t *testing.T) []endpointContract {
	t.Helper()
	body, err := os.ReadFile("internal/spec/endpoints.json")
	if err != nil {
		t.Fatal(err)
	}
	var snapshot struct {
		BaseURL   string
		Endpoints []endpointContract
	}
	if err := json.Unmarshal(body, &snapshot); err != nil {
		t.Fatal(err)
	}
	if snapshot.BaseURL != DefaultBaseURL || len(snapshot.Endpoints) == 0 {
		t.Fatalf("invalid endpoint snapshot: baseURL=%q, endpoints=%d", snapshot.BaseURL, len(snapshot.Endpoints))
	}
	return snapshot.Endpoints
}

// setContractExample converts the independently stored documentation example
// to the corresponding Go parameter type. Reflection is confined to tests;
// all SDK calls and examples remain statically typed in production code.
func setContractExample(t *testing.T, field reflect.Value, example string) {
	t.Helper()
	if field.Kind() == reflect.Ptr {
		field.Set(reflect.New(field.Type().Elem()))
		field = field.Elem()
	}
	switch field.Kind() {
	case reflect.String:
		field.SetString(example)
	case reflect.Int, reflect.Int64:
		value, err := strconv.ParseInt(example, 10, field.Type().Bits())
		if err != nil {
			t.Fatal(err)
		}
		field.SetInt(value)
	default:
		t.Fatalf("unsupported parameter type %s", field.Type())
	}
}

func TestEndpointContracts(t *testing.T) {
	contracts := loadEndpointContracts(t)
	names := make(map[string]bool, len(contracts))
	clientType := reflect.TypeOf((*Client)(nil))
	for _, contract := range contracts {
		if names[contract.Method] {
			t.Fatalf("duplicate method in snapshot: %s", contract.Method)
		}
		names[contract.Method] = true
		if !strings.HasPrefix(contract.RequestPath, "/") || !strings.HasPrefix(contract.DocURL, "https://docs.hyblockcapital.com/") {
			t.Fatalf("invalid endpoint contract: %+v", contract)
		}
		t.Run(contract.Method, func(t *testing.T) {
			// A mock server under /v2 catches incorrect base-path joins as
			// well as swapped paths between individual endpoint methods.
			var requests atomic.Int32
			var expectedQuery atomic.Value
			expectedQuery.Store("")
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests.Add(1)
				if r.Method != http.MethodGet || r.URL.Path != "/v2"+contract.RequestPath {
					t.Errorf("request = %s %s, want GET /v2%s", r.Method, r.URL.Path, contract.RequestPath)
				}
				if got, want := r.URL.Query().Encode(), expectedQuery.Load().(string); got != want {
					t.Errorf("query = %s, want %s", got, want)
				}
				if r.Header.Get("x-api-key") != "test-key" || r.Header.Get("User-Agent") != DefaultUserAgent {
					t.Error("missing SDK request headers")
				}
				accept := "application/json"
				if contract.Method == "Ping" {
					accept = "text/plain"
				}
				if got := r.Header.Get("Accept"); got != accept {
					t.Errorf("Accept = %q, want %q", got, accept)
				}
				if contract.Decommissioned {
					w.WriteHeader(http.StatusGone)
					fmt.Fprint(w, `{"detail":{"error_code":"GONE","message":"endpoint decommissioned"}}`)
					return
				}
				switch contract.Method {
				case "Ping":
					fmt.Fprint(w, "success")
				case "Catalog":
					fmt.Fprint(w, `{"data":{"binance_perp_stable":["BTC"]}}`)
				case "EndpointInfo", "ProfilesToolData":
					fmt.Fprint(w, `{"data":{},"metadata":{"exchanges":[],"unsupportedExchanges":[]}}`)
				default:
					fmt.Fprint(w, `{"data":[],"metadata":{"exchanges":[],"unsupportedExchanges":[]}}`)
				}
			}))
			defer server.Close()
			client := newTestClient(t, server, WithBaseURL(server.URL+"/v2"))
			method := reflect.ValueOf(client).MethodByName(contract.Method)
			if !method.IsValid() {
				t.Fatal("documented method is missing")
			}
			mt := method.Type()
			contextType := reflect.TypeOf((*context.Context)(nil)).Elem()
			errorType := reflect.TypeOf((*error)(nil)).Elem()
			if mt.NumOut() != 2 || mt.Out(1) != errorType || mt.NumIn() < 1 || mt.In(0) != contextType {
				t.Fatalf("unexpected method signature %s", mt)
			}
			ctx := reflect.ValueOf(context.Background())
			if contract.Method == "Ping" {
				if mt.NumIn() != 1 || mt.Out(0).Kind() != reflect.String {
					t.Fatalf("unexpected Ping signature %s", mt)
				}
				got := method.Call([]reflect.Value{ctx})
				if !got[1].IsNil() || got[0].String() != "success" || requests.Load() != 1 {
					t.Fatalf("unexpected ping: %v", got)
				}
				return
			}
			wantResponse := contract.ResponseSchema
			if contract.Decommissioned {
				wantResponse = "RawResponse"
			}
			if mt.NumIn() != 2 || mt.In(1).Kind() != reflect.Struct || mt.In(1).Name() != contract.Method+"Params" ||
				mt.Out(0).Kind() != reflect.Ptr || mt.Out(0).Elem().Name() != wantResponse {
				t.Fatalf("signature %s does not match contract response %s", mt, wantResponse)
			}

			// Validate both the required-only request (omission of every
			// optional parameter) and the fully populated documented example.
			for _, includeOptional := range []bool{false, true} {
				params := reflect.New(mt.In(1)).Elem()
				if params.NumField() != len(contract.Params) {
					t.Fatalf("Go parameter count %d, spec %d", params.NumField(), len(contract.Params))
				}
				want := make(url.Values)
				requiredFields := make(map[string]int)
				for _, spec := range contract.Params {
					index := -1
					for i := 0; i < params.NumField(); i++ {
						if strings.EqualFold(params.Type().Field(i).Name, spec.Name) {
							index = i
							break
						}
					}
					if index == -1 {
						t.Fatalf("query parameter %q missing from Go params", spec.Name)
					}
					field := params.Field(index)
					if spec.Required == (field.Kind() == reflect.Ptr) {
						t.Fatalf("incorrect optionality of %s (%s)", spec.Name, field.Type())
					}
					example := spec.Example
					required := spec.Required
					// The deprecated aliases now require the documented
					// replacement endpoint's anchor mode.
					if contract.Deprecated && spec.Name == "advanceFilter" {
						example = string(AdvanceFilterAnchor1h)
						required = true
					}
					if required {
						requiredFields[spec.Name] = index
					}
					if required || includeOptional {
						setContractExample(t, field, example)
						want.Set(spec.Name, example)
					}
				}
				expectedQuery.Store(want.Encode())
				before := requests.Load()
				got := method.Call([]reflect.Value{ctx, params})
				if contract.Decommissioned {
					if got[1].IsNil() || !errors.Is(got[1].Interface().(error), ErrGone) || !got[0].IsNil() {
						t.Fatalf("expected ErrGone, got %v", got)
					}
				} else if !got[1].IsNil() || got[0].IsNil() {
					t.Fatalf("documented request failed: %v", got[1])
				}
				if requests.Load() != before+1 {
					t.Fatalf("expected one network request, got %d", requests.Load()-before)
				}
				// Every required parameter must fail locally when absent,
				// even when all other parameters are valid.
				for name, index := range requiredFields {
					invalid := reflect.New(params.Type()).Elem()
					invalid.Set(params)
					invalid.Field(index).SetZero()
					got := method.Call([]reflect.Value{ctx, invalid})
					var paramErr *ParamError
					if got[1].IsNil() || !errors.As(got[1].Interface().(error), &paramErr) || paramErr.Field != name {
						t.Errorf("missing %s: expected ParamError for field, got %v", name, got[1])
					}
					if requests.Load() != before+1 {
						t.Fatal("invalid parameters reached the network")
					}
					if invalid.Field(index).Kind() == reflect.String {
						invalid.Field(index).SetString(" \t")
						got := method.Call([]reflect.Value{ctx, invalid})
						if got[1].IsNil() || !errors.As(got[1].Interface().(error), &paramErr) || paramErr.Field != name {
							t.Errorf("blank %s: expected ParamError, got %v", name, got[1])
						}
						if requests.Load() != before+1 {
							t.Fatal("blank required parameter reached the network")
						}
					}
				}
			}
		})
	}
	// Catch accidental new or missing methods not represented by the spec,
	// except the intentionally public client/pagination helpers.
	for i := 0; i < clientType.NumMethod(); i++ {
		method := clientType.Method(i).Name
		if method != "Do" && method != "FetchAllOpenInterest" && !names[method] {
			t.Errorf("SDK method %s is missing from the endpoint snapshot", method)
		}
	}
}
