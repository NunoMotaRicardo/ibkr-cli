package cli

import (
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/spf13/cobra"

	"github.com/NunoMotaRicardo/ibkr-cli/internal/mcp"
)

// A batch snapshot may hold at most this many contracts x fields; the provider
// returns two fields when none are named.
const (
	snapshotBatchPoints = 100
	snapshotDefaultN    = 2
	quoteMaxCols        = 14
)

func (a *App) quoteCmd() *cobra.Command {
	var exchange, data string
	var ex extra
	c := &cobra.Command{Use: "quote <contract_id[@exchange]>...", Short: "Price snapshot (last, bid/ask) for one or more contract ids", Args: minArgs(1),
		Long: "Price snapshot. --data selects market_data_names, e.g. --data last,bid_ask,change,volume,option_greeks.\n" +
			"Futures and futures options need an exchange: --exchange CME, or per contract as id@CME.\n" +
			"Several contracts are requested in batches (SMART unless an exchange is given).",
		RunE: func(cmd *cobra.Command, args []string) error {
			t, err := a.lookupTool(cmd.Context(), "get_price_snapshot")
			if err != nil {
				return err
			}
			q := &quoteRun{app: a, tool: t, exchange: exchange, data: data, ex: ex}
			if len(args) > 1 && mcp.HasParam(t.InputSchema, "contract_id_exs") {
				return q.batch(cmd, args)
			}
			return q.each(cmd, args)
		}}
	c.Flags().StringVar(&exchange, "exchange", "", "exchange (required for futures / futures options)")
	c.Flags().StringVar(&data, "data", "", "market data fields, comma-separated (default last,bid_ask)")
	ex.register(c)
	return c
}

type quoteRun struct {
	app            *App
	tool           mcp.Tool
	exchange, data string
	ex             extra
	rows           []map[string]any
	cols           []string
}

func (q *quoteRun) call(cmd *cobra.Command, kv []string) (*mcp.CallResult, error) {
	kvAdd(&kv, "market_data_names", q.data)
	args, err := mcp.BuildArgs(q.tool.InputSchema, append(kv, q.ex.args...), q.ex.json)
	if err != nil {
		return nil, usageErr("%v\nRun `ibkr-cli describe get_price_snapshot`.", err)
	}
	return q.app.callTool(cmd.Context(), q.tool, args, callOpts{})
}

// each requests one contract per call.
func (q *quoteRun) each(cmd *cobra.Command, ids []string) error {
	for _, id := range ids {
		conid, exch, ok := strings.Cut(id, "@")
		if !ok {
			exch = q.exchange
		}
		kv := []string{pk(q.tool, "contract_id") + "=" + conid}
		kvAdd(&kv, "exchange", exch)
		res, err := q.call(cmd, kv)
		if err != nil {
			return err
		}
		if q.app.opts.raw {
			if err := q.app.emit(res, View{}); err != nil {
				return err
			}
			continue
		}
		q.add(id, res.Data())
	}
	return q.write()
}

// batch requests several contracts per call, within the provider's size limit.
func (q *quoteRun) batch(cmd *cobra.Command, ids []string) error {
	fields := len(splitIDs(q.data))
	if fields == 0 {
		fields = snapshotDefaultN
	}
	size := max(1, snapshotBatchPoints/fields)
	var keys []string
	byKey := map[string]string{} // requested key -> argument as typed
	for _, id := range ids {
		key := id
		if !strings.Contains(id, "@") {
			exch := q.exchange
			if exch == "" {
				exch = "SMART"
			}
			key = id + "@" + exch
		}
		if _, dup := byKey[key]; !dup {
			byKey[key] = id
			keys = append(keys, key)
		}
	}
	var empty []string
	for chunk := range slices.Chunk(keys, size) {
		res, err := q.call(cmd, []string{"contract_id_exs=" + strings.Join(chunk, ",")})
		if err != nil {
			return err
		}
		if q.app.opts.raw {
			if err := q.app.emit(res, View{}); err != nil {
				return err
			}
			continue
		}
		m, _ := res.Data().(map[string]any)
		if !slices.ContainsFunc(chunk, func(k string) bool { _, ok := m[k]; return ok }) {
			// not the documented keyed shape: show it rather than guess
			return q.app.emit(res, View{Verbatim: true})
		}
		for _, k := range chunk {
			d, ok := m[k].(map[string]any)
			if !ok {
				empty = append(empty, byKey[k])
				d = map[string]any{}
			}
			q.add(byKey[k], d)
		}
	}
	if len(empty) > 0 {
		fmt.Fprintf(q.app.Err, "no data for %s (unavailable or timed out; not a zero price)\n", strings.Join(empty, ", "))
	}
	return q.write()
}

func (q *quoteRun) add(id string, data any) {
	row := map[string]any{"contract_id": id}
	switch d := data.(type) {
	case map[string]any:
		for k, v := range flatten(d) {
			row[k] = v
		}
	default:
		row["value"] = d
	}
	var keys []string
	for k := range row {
		if k != "contract_id" && !hidden(k, View{}) && !slices.Contains(q.cols, k) {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	q.cols = append(q.cols, keys...)
	q.rows = append(q.rows, row)
}

func (q *quoteRun) write() error {
	if q.app.opts.raw {
		return nil
	}
	cols := append([]string{"contract_id"}, q.cols...)
	if f := parseFields(q.app.opts.fields); len(f) > 0 {
		cols = f
	} else if len(cols) > quoteMaxCols {
		fmt.Fprintf(q.app.Err, "%d more columns not shown: %s (select with --fields)\n", len(cols)-quoteMaxCols, strings.Join(cols[quoteMaxCols:], ","))
		cols = cols[:quoteMaxCols]
	}
	return q.app.writeResult(&Result{List: len(q.rows) > 1, Cols: cols, Rows: q.rows})
}
