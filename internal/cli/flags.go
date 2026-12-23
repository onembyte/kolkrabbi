package cli

import (
	"strings"

	"github.com/onembyte/kolkrabbi/internal/engine"
	"github.com/onembyte/kolkrabbi/internal/provider"
)

// options are the settings one kolk run takes from its command line. Every
// field is optional: an empty options must produce a working agent, because
// `kolk` with no arguments is the product's front door.
type options struct {
	model        string
	mode         string
	effort       string
	session      string
	baseURL      string
	prompt       string
	permission   string
	resume       bool
	debug        bool
	outputFormat string
	rest         []string // positional words, joined into the prompt
}

// flagDef is one command-line flag. The table below is the single source for
// both parsing and `kolk help`, so a flag can never exist without being
// documented, and documentation can never drift from behaviour.
type flagDef struct {
	long    string // without the leading --
	short   string // without the leading -; "" if there is none
	arg     string // placeholder shown in help; "" means the flag is a boolean
	summary string
	set     func(o *options, v string)
}

var flagTable = []flagDef{
	{long: "model", short: "m", arg: "<id>", summary: "use a specific model for this run",
		set: func(o *options, v string) { o.model = provider.ResolveModelAlias(v) }},
	{long: "mode", arg: "<chat|code|agent>", summary: "chat = no tools · code = tool loop (default) · agent = orchestrated",
		set: func(o *options, v string) { o.mode = v }},
	{long: "effort", short: "e", arg: "<low|medium|high|max|ultra>", summary: "select model tier and reasoning/tool budgets",
		set: func(o *options, v string) { o.effort = v }},
	{long: "print", short: "p", arg: "<prompt>", summary: "single-shot: run one turn, then exit",
		set: func(o *options, v string) { o.prompt = v }},
	{long: "output-format", arg: "<text|stream-json>", summary: "output format for single-shot runs (default text)",
		set: func(o *options, v string) { o.outputFormat = v }},
	{long: "session", short: "s", arg: "<id>", summary: "resume a specific session",
		set: func(o *options, v string) { o.session = v }},
	{long: "resume", short: "r", summary: "resume the most recent session",
		set: func(o *options, _ string) { o.resume = true }},
	{long: "permission", short: "P", arg: "<ask|auto-approve|full-auto>",
		summary: "how much may happen without asking (default ask)",
		set:     func(o *options, v string) { o.permission = v }},
	{long: "base-url", arg: "<url>", summary: "any OpenAI-compatible endpoint (Ollama, LiteLLM, vLLM, mock); used without a key — the OpenRouter key only ever goes to openrouter.ai",
		set: func(o *options, v string) { o.baseURL = v }},
	{long: "debug", summary: "write a scrubbed diagnostic log for this session, and say where",
		set: func(o *options, _ string) { o.debug = true }},
}

func lookupFlag(arg string) *flagDef { return flagIn(flagTable, arg) }

func flagIn(table []flagDef, arg string) *flagDef {
	switch {
	case strings.HasPrefix(arg, "--"):
		name := strings.TrimPrefix(arg, "--")
		for i := range table {
			if table[i].long == name {
				return &table[i]
			}
		}
	case strings.HasPrefix(arg, "-") && len(arg) > 1:
		name := strings.TrimPrefix(arg, "-")
		for i := range table {
			if table[i].short != "" && table[i].short == name {
				return &table[i]
			}
		}
	}
	return nil
}

// parseFlags turns a command line into options.
func parseFlags(args []string) (*options, error) {
	o := &options{}
	if err := readFlags(flagTable, o, "kolk help", args); err != nil {
		return nil, err
	}
	if o.prompt == "" && len(o.rest) > 0 {
		o.prompt = strings.Join(o.rest, " ")
	}
	if o.mode != "" && !releaseMode(o.mode) {
		return nil, usagef("unknown mode %q (chat|code|agent)", o.mode)
	}
	return o, nil
}

// readFlags sets the flags of a table that args has, and leaves the other words in
// o.rest. Unknown flags and missing values are errors rather than silently ignored
// words: a typo'd -mdoel used to become part of the prompt and get billed to the wrong
// model. help is the command that lists them.
func readFlags(table []flagDef, o *options, help string, args []string) error {
	for i := 0; i < len(args); i++ {
		arg := args[i]

		// "--" ends flag parsing; everything after it is prompt text, which is
		// the only way to start a prompt with a dash.
		if arg == "--" {
			o.rest = append(o.rest, args[i+1:]...)
			break
		}

		// --long=value, so a value that starts with a dash can still be passed.
		if name, value, ok := strings.Cut(arg, "="); ok && strings.HasPrefix(arg, "--") {
			f := flagIn(table, name)
			if f == nil {
				return usagef("unknown flag %q (try `%s`)", name, help)
			}
			if f.arg == "" {
				return usagef("flag --%s takes no value", f.long)
			}
			f.set(o, value)
			continue
		}

		f := flagIn(table, arg)
		if f == nil {
			if strings.HasPrefix(arg, "-") && arg != "-" {
				return usagef("unknown flag %q (try `%s`)", arg, help)
			}
			o.rest = append(o.rest, arg)
			continue
		}
		if f.arg == "" {
			f.set(o, "")
			continue
		}
		i++
		if i >= len(args) {
			return usagef("flag %s needs a value: %s %s", arg, arg, f.arg)
		}
		f.set(o, args[i])
	}
	return nil
}

func releaseMode(mode string) bool {
	for _, candidate := range engine.Modes {
		if mode == candidate {
			return true
		}
	}
	return false
}
