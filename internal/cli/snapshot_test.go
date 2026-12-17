package cli

import (
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/NunoMotaRicardo/ibkr-cli/internal/mcp"
	"github.com/NunoMotaRicardo/ibkr-cli/internal/testfake"
)

const snapshotFile = "../../specs/provider/tools-snapshot.json"

// snapshotIBKR is a fake exposing the committed provider schemas, so curated
// commands are checked against real parameter names rather than invented ones.
func snapshotIBKR(t *testing.T) *testfake.Fake {
	t.Helper()
	s, err := mcp.ReadSnapshot(snapshotFile)
	if err != nil {
		t.Fatal(err)
	}
	f := testfake.New()
	t.Cleanup(f.Close)
	for _, st := range s.Tools {
		f.Tools = append(f.Tools, testfake.Tool(st.Name, st.Summary, st.InputSchema, st.ReadOnly))
		f.Handlers[st.Name] = func(map[string]any) (string, bool) { return `{}`, false }
	}
	f.Handlers["get_watchlist"] = func(map[string]any) (string, bool) {
		return `{"name":"Tech","hash":"h","instruments":[{"contract_id_ex":"8314","contract_description":"IBM"},{"contract_id_ex":"495512552@CME","contract_description":"ES"}]}`, false
	}
	f.Handlers["get_option_parameters"] = func(map[string]any) (string, bool) {
		return `{"expirations":[{"id":"X1","date":"20270115"}]}`, false
	}
	return f
}

// TestCuratedCommandsMatchSnapshot runs every curated command line against the
// real schemas and checks the arguments that reach the server.
func TestCuratedCommandsMatchSnapshot(t *testing.T) {
	f := snapshotIBKR(t)
	e := newEnv(t, f, true)
	type m = map[string]any
	live := []string{"--contract", "8314", "--side", "BUY", "--qty", "1", "--type", "LMT", "--price", "10", "--tif", "DAY"}
	liveArgs := m{"contract_id_ex": "8314", "side": "BUY", "size": 1.0, "order_type": "LIMIT", "limit_price": 10.0, "tif": "DAY"}
	cases := []struct {
		line []string
		tool string
		want m // nil: only require success
	}{
		{[]string{"search", "AAPL"}, "search_contracts", m{"query": "AAPL"}},
		{[]string{"quote", "8314"}, "get_price_snapshot", m{"contract_id": 8314.0}},
		{[]string{"history", "8314"}, "get_price_history", nil},
		{[]string{"account"}, "get_account_summary", nil},
		{[]string{"balances"}, "get_account_balances", nil},
		{[]string{"positions"}, "get_account_positions", nil},
		{[]string{"orders", "--completed"}, "get_account_orders", m{"show_completed": true}},
		{[]string{"trades", "--period", "7d"}, "get_account_trades", m{"period": "DAYS_7"}},
		{[]string{"perf"}, "get_pa_performance_all_periods", nil},
		{[]string{"perf", "--allocation"}, "get_pa_allocation", m{"type": "ASSET_CLASS"}},
		{[]string{"perf", "--allocation", "--by", "sector"}, "get_pa_allocation", m{"type": "SECTOR"}},
		{[]string{"flow"}, "get_flow_type", nil},
		{[]string{"whats-new"}, "whats_new", nil},
		{[]string{"futures", "8314"}, "search_futures", m{"underlying_contract_id": 8314.0}},
		{[]string{"futures", "8314", "--expired", "--all-contracts"}, "search_futures", m{"underlying_contract_id": 8314.0, "include_expired": true, "representative_only": false}},
		{[]string{"earnings", "8314", "265598", "--type", "recap", "--size", "3"}, "search_earnings_insights", m{"contract_ids": []any{8314.0, 265598.0}, "type": "recap", "size": 3.0}},
		{[]string{"earnings", "--id", "abc"}, "get_earnings_insight", m{"id": "abc"}},
		{[]string{"themes", "--selector", "S"}, "get_screener_themes", m{"selector": "S"}},
		{[]string{"themes", "--id", "k"}, "get_theme_details", m{"key": "k"}},
		{[]string{"themes", "--company", "8314"}, "get_company_themes", m{"contract_id": 8314.0}},
		{[]string{"topics", "solar"}, "search_investment_topics", m{"query": "solar"}},
		{[]string{"options", "params", "8314"}, "get_option_parameters", nil},
		{[]string{"options", "chain", "--underlying", "8314", "--expiry", "20270115"}, "get_option_data", m{"expiration_id": "X1"}},
		{[]string{"screener", "asset-classes"}, "get_screener_asset_classes", nil},
		{[]string{"screener", "templates", "--selector", "S"}, "get_screener_templates", m{"selector": "S"}},
		{[]string{"screener", "capabilities", "--selector", "S"}, "get_screener_capabilities", m{"selector": "S"}},
		{[]string{"screener", "industries", "--selector", "S"}, "get_screener_industries", m{"selector": "S"}},
		{[]string{"screener", "saved"}, "list_saved_screeners", nil},
		{[]string{"screener", "run", "2"}, "run_saved_screener", m{"screener_id": "2"}},
		{[]string{"screener", "preview", "selector=S", "locations=L"}, "preview_screener", m{"selector": "S", "locations": []any{"L"}}},
		{[]string{"screener", "run", "2", "--max", "20"}, "run_saved_screener", m{"screener_id": "2", "max_results": 20.0}},
		{[]string{"screener", "preview", "selector=S", "locations=L", "--max", "5"}, "preview_screener", m{"selector": "S", "locations": []any{"L"}, "max_results": 5.0}},
		{[]string{"screener", "show", "2"}, "get_saved_screener", m{"screener_id": "2"}},
		{[]string{"screener", "create", "name=n", "selector=S", "locations=L", "--yes"}, "create_saved_screener", m{"name": "n", "selector": "S", "locations": []any{"L"}}},
		{[]string{"screener", "update", "2", "name=n", "selector=S", "locations=L", "--yes"}, "update_saved_screener", m{"screener_id": "2", "name": "n", "selector": "S", "locations": []any{"L"}}},
		{[]string{"screener", "delete", "2", "--yes"}, "delete_saved_screener", m{"screener_id": "2"}},
		{[]string{"company", "8314", "--types", "company_competitor", "--include", "link_info", "--max", "3"}, "get_company_connections", m{"contract_id": 8314.0, "link_types": []any{"company_competitor"}, "include": []any{"link_info"}, "max": 3.0}},
		{[]string{"instruction", "combo", "--leg", "11@SMART:1", "--leg", "12:-1"}, "get_combo_identifier", m{"legs": []any{m{"contract_id_ex": "11@SMART", "size": 1.0}, m{"contract_id_ex": "12", "size": -1.0}}}},
		{[]string{"search", "AAPL", "--language", "pt_PT"}, "search_contracts", m{"query": "AAPL", "language": "pt_PT"}},
		{[]string{"history", "8314", "--corporate-actions"}, "get_price_history", nil},
		{[]string{"trades", "--period", "3q"}, "get_account_trades", m{"period": "THREE_QUARTERS_AGO"}},
		{[]string{"quote", "495512552@CME"}, "get_price_snapshot", m{"contract_id": 495512552.0, "exchange": "CME"}},
		{[]string{"quote", "8314", "495512552@CME", "--data", "last"}, "get_price_snapshot", m{"contract_id_exs": []any{"8314@SMART", "495512552@CME"}, "market_data_names": []any{"last"}}},
		{[]string{"watchlists"}, "get_watchlists", nil},
		{[]string{"watchlist", "7"}, "get_watchlist", m{"id": "7"}},
		{[]string{"watchlist", "create", "n", "--contracts", "8314", "--yes"}, "create_watchlist", m{"name": "n", "instruments": []any{"8314"}}},
		{[]string{"watchlist", "edit", "7", "--add", "265598", "--yes"}, "edit_watchlist", m{"id": "7", "name": "Tech", "instruments": []any{"8314", "495512552@CME", "265598"}}},
		{[]string{"watchlist", "edit", "7", "--remove", "495512552", "--name", "New", "--yes"}, "edit_watchlist", m{"id": "7", "name": "New", "instruments": []any{"8314"}}},
		{[]string{"watchlist", "delete", "7", "--yes"}, "delete_watchlist", m{"id": "7"}},
		{[]string{"alerts"}, "get_alerts", nil},
		{[]string{"alert", "5"}, "get_alert", m{"id": "5"}},
		{[]string{"alert", "create", "symbol=A", "condition_type=LAST", "operator=GTE", "value=1", "--yes"}, "create_alert", nil},
		{[]string{"alert", "update", "id=5", "symbol=A", "condition_type=LAST", "operator=GTE", "value=1", "--yes"}, "update_alert", nil},
		{[]string{"feedback", "please", "add", "x", "--yes"}, "provide_customer_feedback", m{"feedback_text": "please add x"}},
		{[]string{"alert", "delete", "5", "6", "--yes"}, "delete_alert", m{"ids": []any{"5", "6"}}},
		{[]string{"alert", "status", "5", "off", "--yes"}, "set_alert_status", m{"ids": []any{"5"}, "action": "PAUSE"}},
		{[]string{"instruction", "list"}, "get_order_instructions", nil},
		{[]string{"instruction", "create", "--contract", "8314", "--side", "buy", "--qty", "1", "--type", "LMT", "--price", "10", "--tif", "GTC", "--yes"}, "create_order_instruction",
			m{"contract_id_ex": "8314", "side": "BUY", "quantity": 1.0, "order_type": "LIMIT", "limit_price": 10.0, "time_in_force": "GTC"}},
		{[]string{"instruction", "delete", "3", "--yes"}, "delete_order_instruction", m{"id": "3"}},
		{[]string{"order", "rules", "--contract", "8314", "--side", "buy", "--position-close"}, "get_order_rules", m{"contract_id_ex": "8314", "side": "BUY", "is_position_close": true}},
		{append([]string{"order", "preview"}, live...), "preview_order", liveArgs},
		{append([]string{"order", "submit", "--yes"}, live...), "submit_order", liveArgs},
		{[]string{"order", "submit", "--contract", "8314", "--side", "SELL", "--cash-size", "100", "--type", "STP_LMT", "--price", "9", "--stop-price", "9.5", "--tif", "DAY", "--outside-rth=false", "--yes"}, "submit_order",
			m{"contract_id_ex": "8314", "side": "SELL", "cash_size": 100.0, "order_type": "STOP_LIMIT", "limit_price": 9.0, "stop_price": 9.5, "tif": "DAY", "outside_rth": false}},
		{append([]string{"order", "modify", "--order-id", "9", "--yes"}, live...), "modify_order", nil},
		{[]string{"order", "status", "9"}, "get_order_status", m{"order_id": "9"}},
		{[]string{"order", "cancel", "--order-id", "9", "--yes"}, "cancel_order", m{"order_id": "9"}},
		{[]string{"order", "answer", "--correlation-id", "c", "--question-id", "q", "--value", "Yes", "--yes"}, "answer_order_question", m{"correlation_id": "c", "question_id": "q", "value": "Yes"}},
	}
	for _, c := range cases {
		before := len(f.CallsTo(c.tool))
		if code := e.run(c.line...); code != 0 {
			t.Errorf("%v: exit %d: %s", c.line, code, e.err.String())
			continue
		}
		calls := f.CallsTo(c.tool)
		if len(calls) <= before {
			t.Errorf("%v: %s not called", c.line, c.tool)
			continue
		}
		if got := calls[len(calls)-1].Args; c.want != nil && !reflect.DeepEqual(got, c.want) {
			t.Errorf("%v: args %#v want %#v", c.line, got, c.want)
		}
	}
}

// Only these snapshot tools can move a live order; a new one must be reviewed.
func TestSnapshotOrderTools(t *testing.T) {
	s, err := mcp.ReadSnapshot(snapshotFile)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, st := range s.Tools {
		if mcp.Classify(mcp.Tool{Name: st.Name, Annotations: &mcp.Annotations{ReadOnlyHint: st.ReadOnly}}) == mcp.KindOrder {
			got = append(got, st.Name)
		}
	}
	slices.Sort(got)
	if want := []string{"answer_order_question", "cancel_order", "modify_order", "submit_order"}; !slices.Equal(got, want) {
		t.Fatalf("order tools %v want %v", got, want)
	}
}

func TestOrderCommandsGatedWithoutYes(t *testing.T) {
	f := snapshotIBKR(t)
	e := newEnv(t, f, true)
	for _, line := range [][]string{
		{"order", "answer", "--correlation-id", "c", "--question-id", "q", "--value", "Yes"},
		{"call", "answer_order_question", "correlation_id=c", "question_id=q", "value=Yes"},
		{"order", "cancel", "--order-id", "9"},
	} {
		if code := e.run(line...); code != 4 || !strings.Contains(e.err.String(), "LIVE") || (line[0] == "order" && !strings.Contains(e.err.String(), "arguments:")) {
			t.Errorf("%v: %d %s", line, code, e.err.String())
		}
	}
	if len(f.Calls) != 0 {
		t.Fatalf("sent without --yes: %v", f.Calls)
	}
}

func TestOrderErrorResultIsAmbiguous(t *testing.T) {
	f := snapshotIBKR(t)
	f.Handlers["answer_order_question"] = func(map[string]any) (string, bool) { return "question expired", true }
	f.Handlers["cancel_order"] = func(map[string]any) (string, bool) { return "broker timeout", true }
	e := newEnv(t, f, true)
	for _, line := range [][]string{
		{"order", "answer", "--correlation-id", "c", "--question-id", "q", "--value", "Yes", "--yes"},
		{"call", "cancel_order", "order_id=9", "--yes"},
	} {
		if code := e.run(line...); code != 5 || !strings.Contains(e.err.String(), "NOT retrying") {
			t.Errorf("%v: %d %s", line, code, e.err.String())
		}
	}
	if len(f.CallsTo("answer_order_question")) != 1 || len(f.CallsTo("cancel_order")) != 1 {
		t.Fatalf("retried: %v", f.Calls)
	}
	// a request the server rejected as invalid never ran
	delete(f.Handlers, "cancel_order")
	if code := e.run("order", "cancel", "--order-id", "9", "--yes"); code != 1 {
		t.Fatalf("rpc invalid params: %d %s", code, e.err.String())
	}
}

func TestAnswerTimeoutNotRetried(t *testing.T) {
	f := snapshotIBKR(t)
	f.Hang["answer_order_question"] = true
	e := newEnv(t, f, true)
	e.app.HC = &http.Client{}
	code := e.app.Execute([]string{"--server", f.MCPURL(), "--timeout", "200ms", "order", "answer", "--correlation-id", "c", "--question-id", "q", "--value", "Yes", "--yes"})
	if code != 5 || len(f.CallsTo("answer_order_question")) != 1 {
		t.Fatalf("%d %v %s", code, f.Calls, e.err.String())
	}
}

func TestModifyPreviewAndPreviewErrors(t *testing.T) {
	f := snapshotIBKR(t)
	e := newEnv(t, f, true)
	line := []string{"order", "modify", "--order-id", "9", "--contract", "8314", "--side", "BUY", "--qty", "1", "--type", "MKT", "--tif", "DAY", "--yes"}
	if code := e.run(line...); code != 0 {
		t.Fatalf("%d %s", code, e.err.String())
	}
	p := f.CallsTo("preview_order")
	if len(p) != 1 || p[0].Args["order_id"] != nil || p[0].Args["contract_id_ex"] != "8314" {
		t.Fatalf("preview args %v", p)
	}
	if f.CallsTo("modify_order")[0].Args["order_id"] != "9" {
		t.Fatal("modify lost order_id")
	}
	f.Handlers["preview_order"] = func(map[string]any) (string, bool) { return `{"errors":[{"text":"no funds"}]}`, false }
	if code := e.run(line...); code != 1 || !strings.Contains(e.err.String(), "no funds") || len(f.CallsTo("modify_order")) != 1 {
		t.Fatalf("preview errors ignored: %d %s", code, e.err.String())
	}
}

func TestPendingQuestionShownVerbatim(t *testing.T) {
	f := snapshotIBKR(t)
	long := strings.Repeat("price  cap warning ", 30) + "END"
	f.Handlers["submit_order"] = func(map[string]any) (string, bool) {
		return `{"correlation_id":"c1","pending_question":{"question_id":"q1","message":"` + long + `","answers":["Yes","No"]}}`, false
	}
	e := newEnv(t, f, true)
	for _, extra := range [][]string{nil, {"--json"}} {
		line := append([]string{"order", "submit", "--contract", "8314", "--side", "BUY", "--qty", "1", "--type", "MKT", "--tif", "DAY", "--yes"}, extra...)
		if code := e.run(line...); code != 0 {
			t.Fatalf("%d %s", code, e.err.String())
		}
		if !strings.Contains(e.out.String(), long) || !strings.Contains(e.out.String(), "c1") || !strings.Contains(e.err.String(), "BROKER QUESTION PENDING") {
			t.Fatalf("out=%s err=%s", e.out.String(), e.err.String())
		}
	}
}

func TestWatchlistEditRefusesUnreadableList(t *testing.T) {
	f := snapshotIBKR(t)
	f.Handlers["get_watchlist"] = func(map[string]any) (string, bool) { return `{"name":"Tech","instruments":[{"symbol":"IBM"}]}`, false }
	e := newEnv(t, f, true)
	if code := e.run("watchlist", "edit", "7", "--add", "1", "--yes"); code != 1 || len(f.CallsTo("edit_watchlist")) != 0 {
		t.Fatalf("%d %s", code, e.err.String())
	}
}

func TestWatchlistEditNeedsYes(t *testing.T) {
	f := snapshotIBKR(t)
	e := newEnv(t, f, true)
	if code := e.run("watchlist", "edit", "7", "--remove", "8314"); code != 4 || len(f.CallsTo("edit_watchlist")) != 0 || !strings.Contains(e.err.String(), "495512552@CME") {
		t.Fatalf("%d %s", code, e.err.String())
	}
	if code := e.run("watchlist", "edit", "7", "--remove", "999", "--yes"); code != 2 {
		t.Fatalf("unknown id: %d", code)
	}
}

func TestTickerRejectedWhereIDNeeded(t *testing.T) {
	f := snapshotIBKR(t)
	e := newEnv(t, f, true)
	for _, line := range [][]string{{"earnings", "AAPL"}, {"futures", "ES"}} {
		if code := e.run(line...); code != 2 || !strings.Contains(e.err.String(), "ibkr-cli search") {
			t.Errorf("%v: %d %s", line, code, e.err.String())
		}
	}
}

func TestQuoteBatches(t *testing.T) {
	f := snapshotIBKR(t)
	f.Handlers["get_price_snapshot"] = func(a map[string]any) (string, bool) {
		out := map[string]any{}
		for i, id := range a["contract_id_exs"].([]any) {
			if id == "2@SMART" {
				out[id.(string)] = nil
				continue
			}
			out[id.(string)] = map[string]any{"last": map[string]any{"price": i + 1}}
		}
		b, _ := json.Marshal(out)
		return string(b), false
	}
	e := newEnv(t, f, true)
	args := []string{"quote"}
	for i := 1; i <= 60; i++ {
		args = append(args, strconv.Itoa(i))
	}
	if code := e.run(args...); code != 0 {
		t.Fatalf("%d %s", code, e.err.String())
	}
	calls := f.CallsTo("get_price_snapshot")
	if len(calls) != 2 || len(calls[0].Args["contract_id_exs"].([]any)) != 50 || len(calls[1].Args["contract_id_exs"].([]any)) != 10 {
		t.Fatalf("batches %v", calls)
	}
	if lines := strings.Split(strings.TrimSpace(e.out.String()), "\n"); len(lines) != 61 || !strings.Contains(lines[0], "last.price") {
		t.Fatalf("%s", e.out.String())
	}
	if !strings.Contains(e.err.String(), "no data for 2 ") {
		t.Fatalf("missing note: %s", e.err.String())
	}
}

func TestQuoteUnexpectedBatchShapeShownAsIs(t *testing.T) {
	f := snapshotIBKR(t)
	f.Handlers["get_price_snapshot"] = func(map[string]any) (string, bool) { return `{"snapshots":[1]}`, false }
	e := newEnv(t, f, true)
	if code := e.run("quote", "1", "2"); code != 0 || !strings.Contains(e.out.String(), `"snapshots"`) {
		t.Fatalf("%d %s %s", code, e.out.String(), e.err.String())
	}
}

func TestComboNeedsTwoLegs(t *testing.T) {
	f := snapshotIBKR(t)
	e := newEnv(t, f, true)
	for _, line := range [][]string{{"instruction", "combo", "--leg", "1:1"}, {"instruction", "combo", "--leg", "1:1", "--leg", "2"}} {
		if code := e.run(line...); code != 2 {
			t.Errorf("%v: %d", line, code)
		}
	}
}

// Response shapes seen from the live connector (field names only, no account data).
func TestCuratedViewsWithRealShapes(t *testing.T) {
	f := snapshotIBKR(t)
	f.Handlers["get_account_orders"] = func(map[string]any) (string, bool) {
		return `{"orders":[{"order_id":1,"primary_description":"AAPL","side":"BUY","order_type":"LIMIT","order_status":"Submitted","total_shares_qty":"3","cum_shares_qty":"0","remaining_shares_qty":"3","limit_price":"10","order_time":"t","secondary_description":"x"}]}`, false
	}
	f.Handlers["get_account_positions"] = func(map[string]any) (string, bool) {
		return `{"positions":[{"asset_class":"STK","contract_description":"APPLE INC","contract_id":265598,"currency":"USD","position":2,"average_price":1.5,"market_price":2,"market_value":4,"unrealized_pnl":1}]}`, false
	}
	f.Handlers["get_option_data"] = func(map[string]any) (string, bool) {
		return `{"currency":"USD","exchange":"SMART","contracts":[{"strike":"345","call_contract_id":1,"call_contract_id_ex":"1@SMART","call_description":"C","put_contract_id":2,"put_contract_id_ex":"2@SMART","put_description":"P"}]}`, false
	}
	f.Handlers["get_price_history"] = func(map[string]any) (string, bool) {
		return `{"chart_start":"a","chart_end":"b","chart_step":86400,"source":"Last","time":["t1","t2"],"open":[1,2],"high":[3,4],"low":[0.5,1],"close":[2,3],"volume":[2.534933E7,10]}`, false
	}
	e := newEnv(t, f, true)
	cases := []struct {
		line []string
		want []string
		not  []string
	}{
		{[]string{"orders"}, []string{"order_id", "AAPL", "order_status", "Submitted", "total_shares_qty"}, nil},
		{[]string{"positions"}, []string{"contract_description", "APPLE INC", "unrealized_pnl"}, nil},
		{[]string{"options", "chain", "--underlying", "1", "--expiry", "20270115"}, []string{"strike", "call_contract_id", "345"}, []string{"_ex"}},
		{[]string{"history", "8314"}, []string{"chart_start: a", "time  open  high  low  close  volume", "t1", "25349330"}, []string{"E7"}},
	}
	f.Handlers["get_option_parameters"] = func(map[string]any) (string, bool) {
		return `{"expirations":[{"id":"X1","date":"20270115"}]}`, false
	}
	for _, c := range cases {
		if code := e.run(c.line...); code != 0 {
			t.Fatalf("%v: %d %s", c.line, code, e.err.String())
		}
		out := e.out.String()
		for _, w := range c.want {
			if !strings.Contains(out, w) {
				t.Errorf("%v: missing %q in\n%s", c.line, w, out)
			}
		}
		for _, w := range c.not {
			if strings.Contains(out, w) {
				t.Errorf("%v: unexpected %q in\n%s", c.line, w, out)
			}
		}
	}
}
