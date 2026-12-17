package cli

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	"github.com/NunoMotaRicardo/ibkr-cli/internal/mcp"
)

func splitIDs(s string) []string {
	var out []string
	for _, v := range strings.Split(s, ",") {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// editWatchlist turns incremental edits into the connector's full replace. It
// refuses to write unless every current instrument was read back, because
// anything missing from the new list is removed.
func (a *App) editWatchlist(cmd *cobra.Command, id, name string, add, remove []string, ex *extra) error {
	incremental := name != "" || len(add) > 0 || len(remove) > 0
	if !incremental {
		if len(ex.args) == 0 && ex.json == "" {
			return usageErr("error: give --name, --add or --remove\nUsage: %s", cmd.UseLine())
		}
		return a.exec(cmd, "edit_watchlist", ex, View{}, callOpts{summary: "REPLACE watchlist " + id},
			func(t mcp.Tool) []string { return []string{pk(t, "id", "watchlist_id") + "=" + id} })
	}
	if len(ex.args) > 0 || ex.json != "" {
		return usageErr("error: use either --name/--add/--remove or --arg/--args-json, not both")
	}
	ctx := cmd.Context()
	get, err := a.lookupTool(ctx, "get_watchlist")
	if err != nil {
		return err
	}
	gargs, err := mcp.BuildArgs(get.InputSchema, []string{pk(get, "id", "watchlist_id") + "=" + id}, "")
	if err != nil {
		return usageErr("%v", err)
	}
	res, err := a.callTool(ctx, get, gargs, callOpts{})
	if err != nil {
		return err
	}
	curName, current, ok := parseWatchlist(res.Data())
	if !ok {
		return failErr("cannot read every instrument of watchlist %s, so it was not changed (see `ibkr-cli watchlist %s --raw`)", id, id)
	}
	if name == "" {
		name = curName
	}
	if name == "" {
		return failErr("watchlist %s has no readable name; pass --name", id)
	}
	for _, r := range remove {
		i := findInstrument(current, r)
		if i < 0 {
			return usageErr("error: %s is not in watchlist %s (or matches several entries)", r, id)
		}
		current = slices.Delete(current, i, i+1)
	}
	for _, v := range add {
		if !slices.Contains(current, v) {
			current = append(current, v)
		}
	}
	edit, err := a.lookupTool(ctx, "edit_watchlist")
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{pk(edit, "id", "watchlist_id"): id, "name": name, "instruments": current})
	if err != nil {
		return err
	}
	args, err := mcp.BuildArgs(edit.InputSchema, nil, string(body))
	if err != nil {
		return usageErr("%v", err)
	}
	summary := "REPLACE watchlist " + id + " with name " + strconv.Quote(name) + " and instruments [" + strings.Join(current, ", ") + "]"
	out, err := a.callTool(ctx, edit, args, callOpts{summary: summary})
	if err != nil {
		return err
	}
	return a.emit(out, View{})
}

// parseWatchlist returns the name and contract_id_ex list of a get_watchlist
// result; ok is false when the list or any entry's id is missing.
func parseWatchlist(data any) (name string, ids []string, ok bool) {
	m, isMap := data.(map[string]any)
	if !isMap {
		return "", nil, false
	}
	list, isList := m["instruments"].([]any)
	if !isList {
		return "", nil, false
	}
	ids = []string{}
	for _, e := range list {
		em, _ := e.(map[string]any)
		v, _ := em["contract_id_ex"].(string)
		if v == "" {
			return "", nil, false
		}
		ids = append(ids, v)
	}
	name, _ = m["name"].(string)
	return name, ids, true
}

// findInstrument matches an exact contract_id_ex, else a bare id against a
// single "id@exchange" entry.
func findInstrument(ids []string, want string) int {
	if i := slices.Index(ids, want); i >= 0 {
		return i
	}
	found := -1
	for i, v := range ids {
		if base, _, ok := strings.Cut(v, "@"); ok && base == want {
			if found >= 0 {
				return -1
			}
			found = i
		}
	}
	return found
}
