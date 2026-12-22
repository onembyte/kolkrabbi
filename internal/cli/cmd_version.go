package cli

import (
	"context"
	"fmt"

	"github.com/onembyte/kolkrabbi/internal/buildinfo"
)

func (a *app) runVersion(_ context.Context, args []string) error {
	asJSON := len(args) > 0 && args[0] == "--json"
	takes := 0
	if asJSON {
		takes = 1
	}
	if err := refuseExtra("/version", "[--json]", args, takes); err != nil {
		return err
	}
	info := buildinfo.Get()
	if asJSON {
		return a.printJSON(info)
	}
	fmt.Fprintln(a.stdout, info)
	return nil
}
