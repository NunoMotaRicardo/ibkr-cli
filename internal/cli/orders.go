package cli

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/NunoMotaRicardo/ibkr-cli/internal/mcp"
)

type orderFlags struct {
	contract, side, qty, typ, price, tif, orderID string
	stop, cash                                    string
	outsideRTH, positionClose                     bool
	cmd                                           *cobra.Command
	ex                                            extra
}

func (o *orderFlags) register(c *cobra.Command, withOrderID bool) {
	o.cmd = c
	f := c.Flags()
	f.StringVar(&o.contract, "contract", "", "contract id (the contract_id_ex / contract id the tool expects)")
	f.StringVar(&o.side, "side", "", "BUY or SELL")
	f.StringVar(&o.qty, "qty", "", "quantity")
	f.StringVar(&o.typ, "type", "", "order type (live: MARKET, LIMIT, STOP, STOP_LIMIT; instruction: MARKET, LIMIT)")
	f.StringVar(&o.price, "price", "", "limit price")
	f.StringVar(&o.tif, "tif", "", "time in force (live: DAY OVT OND ERL EPD; instruction also GTC OPG)")
	if withOrderID {
		f.StringVar(&o.orderID, "order-id", "", "order id (from `ibkr-cli orders`)")
	}
	o.ex.register(c)
}

// registerLive adds the flags only the live-order tools take.
func (o *orderFlags) registerLive(c *cobra.Command) {
	f := c.Flags()
	f.StringVar(&o.stop, "stop-price", "", "stop (trigger) price, for STOP and STOP_LIMIT")
	f.StringVar(&o.cash, "cash-size", "", "order size in cash instead of --qty (stocks only, see `ibkr-cli order rules`)")
	f.BoolVar(&o.outsideRTH, "outside-rth", false, "allow execution outside regular hours (DAY only)")
	f.BoolVar(&o.positionClose, "position-close", false, "the order only reduces an existing position")
}

// boolArg returns the flag value only when the user set the flag.
func (o *orderFlags) boolArg(name string, v bool) string {
	if f := o.cmd.Flags().Lookup(name); f != nil && f.Changed {
		return strconv.FormatBool(v)
	}
	return ""
}

var orderTypeAlias = map[string]string{"LMT": "LIMIT", "MKT": "MARKET", "STP": "STOP", "STP_LMT": "STOP_LIMIT"}

// kv maps the named flags onto whatever parameter names the live schema uses.
func (o *orderFlags) kv(t mcp.Tool) []string {
	var kv []string
	kvAdd(&kv, pk(t, "contract_id_ex", "contract_id", "conid"), o.contract)
	kvAdd(&kv, pk(t, "side", "action"), strings.ToUpper(o.side))
	kvAdd(&kv, pk(t, "quantity", "qty", "size"), o.qty)
	typ := strings.ToUpper(o.typ)
	if long, ok := orderTypeAlias[typ]; ok {
		typ = long
	}
	kvAdd(&kv, pk(t, "order_type", "type"), typ)
	kvAdd(&kv, pk(t, "price", "limit_price", "lmt_price"), o.price)
	kvAdd(&kv, pk(t, "tif", "time_in_force"), strings.ToUpper(o.tif))
	kvAdd(&kv, pk(t, "order_id", "id"), o.orderID)
	kvAdd(&kv, "stop_price", o.stop)
	kvAdd(&kv, "cash_size", o.cash)
	kvAdd(&kv, "outside_rth", o.boolArg("outside-rth", o.outsideRTH))
	kvAdd(&kv, "is_position_close", o.boolArg("position-close", o.positionClose))
	return kv
}

func (o *orderFlags) summary(verb string) string {
	parts := []string{verb}
	for _, p := range [][2]string{{"side", o.side}, {"qty", o.qty}, {"contract", o.contract}, {"type", o.typ}, {"price", o.price}, {"tif", o.tif}, {"order", o.orderID}} {
		if p[1] != "" {
			parts = append(parts, p[0]+"="+p[1])
		}
	}
	return strings.Join(parts, " ")
}

const orderMissing = "Live-order tools need the orders scope (`ibkr-cli connect --allow-orders`) AND an IBKR account on the AUTONOMOUS flow (check `ibkr-cli flow`). IBKR enables autonomous trading per account after an eligibility check; see wiki/Safety. Under REVIEW_AND_APPROVE use `ibkr-cli instruction create` instead."

func (a *App) instructionCmd() *cobra.Command {
	c := &cobra.Command{Use: "instruction", Short: "Order instructions: reviewable, NOT live orders (create, list, delete)"}
	var of orderFlags
	create := &cobra.Command{Use: "create", Short: "Create an order instruction (needs --yes); prints the review link you must open in IBKR",
		Long: "Creates a reviewable order instruction. Only valid when `ibkr-cli flow` says REVIEW_AND_APPROVE.\nIt is not a live order: the printed link opens IBKR where you review and approve it.\nThe link is ALWAYS printed; show it to the user.",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.exec(cmd, "create_order_instruction", &of.ex, View{}, callOpts{summary: of.summary("create order instruction"), links: "Review link"}, of.kv)
		}}
	of.register(create, false)
	var lex extra
	list := &cobra.Command{Use: "list", Short: "List order instructions", Args: noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.exec(cmd, "get_order_instructions", &lex, View{ListKeys: lk("instructions", "order_instructions")}, callOpts{links: "Review link"}, nil)
		}}
	lex.register(list)
	var dex extra
	del := &cobra.Command{Use: "delete <id>", Short: "Delete an order instruction", Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.exec(cmd, "delete_order_instruction", &dex, View{}, callOpts{summary: "DELETE order instruction " + args[0]},
				func(t mcp.Tool) []string { return []string{pk(t, "instruction_id", "id") + "=" + args[0]} })
		}}
	dex.register(del)
	var legs []string
	var cex extra
	combo := &cobra.Command{Use: "combo --leg contract_id_ex:size --leg ...", Short: "Build an option-combo contract id for `instruction create` (read-only)",
		Long: "Equity/index option legs only. size is positive to buy, negative to sell.\nPass the returned contract_id_ex to `ibkr-cli instruction create --contract`.",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			body, err := comboLegs(legs)
			if err != nil {
				return err
			}
			if body != "" {
				if cex.json != "" {
					return usageErr("error: use either --leg or --args-json")
				}
				cex.json = body
			}
			return a.exec(cmd, "get_combo_identifier", &cex, View{Verbatim: true}, callOpts{}, nil)
		}}
	combo.Flags().StringArrayVar(&legs, "leg", nil, "contract_id_ex:size (repeatable, at least two)")
	cex.register(combo)
	c.AddCommand(create, list, del, combo)
	return c
}

func (a *App) orderCmd() *cobra.Command {
	c := &cobra.Command{Use: "order", Short: "LIVE orders (rules, preview, submit, modify, cancel, status, answer); needs the orders scope + AUTONOMOUS flow",
		Long: "Live-order commands call tools that only exist with the mcp.orders.submit scope and the AUTONOMOUS flow.\n" +
			"Only stocks and single-leg equity/index options can be placed.\n" +
			"Sequence: `order rules`, `order preview`, then `order submit` with identical flags.\n" +
			"submit/modify run preview_order first and stop if it reports errors.\n" +
			"modify replaces the whole order: pass every field, taking unchanged ones from `order status`.\n" +
			"A pending_question in a result means nothing is settled yet: show it verbatim and use `order answer`.\n" +
			"submit/modify/cancel/answer need --yes and are never retried after an error or lost response (exit 5)."}
	mk := func(use, short, long, tool, verb string, withID bool) *cobra.Command {
		var of orderFlags
		cc := &cobra.Command{Use: use, Short: short, Long: long, Args: noArgs,
			RunE: func(cmd *cobra.Command, args []string) error {
				return a.exec(cmd, tool, &of.ex, View{Verbatim: true}, callOpts{summary: of.summary(verb), missingHint: orderMissing}, of.kv)
			}}
		of.register(cc, withID)
		of.registerLive(cc)
		return cc
	}
	preview := mk("preview", "Preview an order (read-only)", "", "preview_order", "preview order", false)
	submit := mk("submit", "Submit a LIVE order", "Submits a LIVE order. preview_order runs first.", "submit_order", "SUBMIT LIVE ORDER", false)
	modify := mk("modify", "Modify a LIVE order (full replace)", "Replaces the order in full: --order-id, --contract, --side, --type, --tif and size are all needed.\nTake unchanged values from `ibkr-cli order status <order_id>`.", "modify_order", "MODIFY LIVE ORDER", true)

	var sex extra
	status := &cobra.Command{Use: "status <order_id>", Short: "Current status and parameters of an order (read-only)", Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.exec(cmd, "get_order_status", &sex, View{Verbatim: true}, callOpts{missingHint: orderMissing},
				func(t mcp.Tool) []string { return []string{pk(t, "order_id", "id") + "=" + args[0]} })
		}}
	sex.register(status)

	var rof orderFlags
	rules := &cobra.Command{Use: "rules --contract <id> --side BUY|SELL", Short: "Order types and times in force allowed for a contract (read-only)", Args: noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return a.exec(cmd, "get_order_rules", &rof.ex, View{Verbatim: true}, callOpts{missingHint: orderMissing}, rof.kv)
		}}
	rof.cmd = rules
	rules.Flags().StringVar(&rof.contract, "contract", "", "contract id (contract_id_ex)")
	rules.Flags().StringVar(&rof.side, "side", "", "BUY or SELL")
	rules.Flags().StringVar(&rof.orderID, "order-id", "", "working order being modified")
	rules.Flags().BoolVar(&rof.positionClose, "position-close", false, "the order only reduces an existing position")
	rof.ex.register(rules)

	var corr, question, value string
	var aex extra
	answer := &cobra.Command{Use: "answer --correlation-id ID --question-id ID --value V", Short: "Answer a broker question; a confirming answer releases the LIVE action",
		Long: "Answers a pending_question returned by submit, modify, cancel or a previous answer.\n" +
			"Show the broker's message to the user verbatim and use the answer they choose, copied from pending_question.answers.\n" +
			"Permission to place an order is not permission to answer its questions. Questions expire after about 2 minutes.",
		Args: noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			summary := "ANSWER BROKER QUESTION " + question + " with " + strconv.Quote(value)
			return a.exec(cmd, "answer_order_question", &aex, View{Verbatim: true}, callOpts{summary: summary, missingHint: orderMissing},
				func(t mcp.Tool) []string {
					var kv []string
					kvAdd(&kv, "correlation_id", corr)
					kvAdd(&kv, "question_id", question)
					kvAdd(&kv, "value", value)
					return kv
				})
		}}
	answer.Flags().StringVar(&corr, "correlation-id", "", "correlation_id of the result that asked")
	answer.Flags().StringVar(&question, "question-id", "", "question_id being answered")
	answer.Flags().StringVar(&value, "value", "", "answer, verbatim from pending_question.answers")
	aex.register(answer)

	var cof orderFlags
	cancel := &cobra.Command{Use: "cancel --order-id <id>", Short: "Cancel a LIVE order", Args: noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			tc, err := a.toolCache(cmd.Context(), false)
			if err != nil {
				return err
			}
			name := ""
			for _, n := range tc.Names() {
				if strings.HasPrefix(n, "cancel") {
					name = n
					break
				}
			}
			if name == "" {
				if tc, err = a.toolCache(cmd.Context(), true); err == nil {
					for _, n := range tc.Names() {
						if strings.HasPrefix(n, "cancel") {
							name = n
							break
						}
					}
				}
			}
			if name == "" {
				return failErr("no cancel tool is available. %s", orderMissing)
			}
			return a.exec(cmd, name, &cof.ex, View{Verbatim: true}, callOpts{summary: cof.summary("CANCEL LIVE ORDER"), missingHint: orderMissing}, cof.kv)
		}}
	cof.register(cancel, true)
	c.AddCommand(rules, preview, submit, modify, cancel, status, answer)
	return c
}

// orderReadTool reports the live-order read tools, whose output must not be trimmed.
func orderReadTool(name string) bool {
	return name == "preview_order" || name == "get_order_status" || name == "get_order_rules"
}

// noteOrderResult warns on stderr when an order result is waiting for an answer.
func (a *App) noteOrderResult(res *mcp.CallResult) {
	if res == nil {
		return
	}
	m, ok := res.Data().(map[string]any)
	if !ok || m["pending_question"] == nil {
		return
	}
	fmt.Fprintln(a.Err, "BROKER QUESTION PENDING: nothing is settled until it is answered (expires in about 2 minutes).\nShow pending_question.message to the user verbatim, then `ibkr-cli order answer --correlation-id ID --question-id ID --value ANSWER --yes`.")
}

// comboLegs turns --leg id:size flags into the legs argument.
func comboLegs(legs []string) (string, error) {
	if len(legs) == 0 {
		return "", nil
	}
	if len(legs) < 2 {
		return "", usageErr("error: a combo needs at least two --leg flags")
	}
	var out []map[string]any
	for _, l := range legs {
		i := strings.LastIndex(l, ":")
		if i <= 0 {
			return "", usageErr("error: --leg %q must be contract_id_ex:size", l)
		}
		n, err := strconv.Atoi(l[i+1:])
		if err != nil || n == 0 {
			return "", usageErr("error: --leg %q: size must be a non-zero integer", l)
		}
		out = append(out, map[string]any{"contract_id_ex": l[:i], "size": n})
	}
	b, err := json.Marshal(map[string]any{"legs": out})
	return string(b), err
}
