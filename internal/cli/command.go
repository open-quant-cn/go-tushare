package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"reflect"
	"regexp"
	"runtime"
	"strconv"
	"strings"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/open-quant-cn/go-tushare/internal/cli/output"
	"github.com/open-quant-cn/go-tushare/tushare"
)

type commandSet struct {
	*cobra.Command
	interactive bool
	status      int
	config      tushare.ClientConfig
}

// Run selects an output mode from the actual process streams.
func Run(ctx context.Context, args []string, in, out, errOut *os.File) int {
	tty := interactive(term.IsTerminal(int(in.Fd())), term.IsTerminal(int(out.Fd())), os.Getenv("TERM"))
	return execute(ctx, args, out, errOut, tty)
}

func interactive(stdin, stdout bool, terminal string) bool {
	return stdin && stdout && terminal != "dumb"
}

var sensitive = regexp.MustCompile(`(?i)https?://[^\s"]+|\{[^\n]*"token"[^\n]*\}`)

func execute(ctx context.Context, args []string, out, errOut io.Writer, interactive bool) int {
	c := newCommands(interactive)
	c.SetArgs(args)
	c.SetOut(out)
	c.SetErr(errOut)
	cmd, err := c.ExecuteContextC(ctx)
	if err == nil {
		return 0
	}
	msg := sensitive.ReplaceAllString(err.Error(), "[redacted]")
	if c.config.Token != "" {
		msg = strings.ReplaceAll(msg, c.config.Token, "***")
	}
	if cmd != nil && !strings.HasPrefix(msg, cmd.Name()+":") {
		msg = cmd.Name() + ": " + msg
	}
	fmt.Fprintln(errOut, msg)
	return c.status
}

func newCommands(interactive bool) *commandSet {
	root := &cobra.Command{
		Use:           "tushare",
		Short:         "Query TuShare Pro using TUSHARE_TOKEN and optional TUSHARE_ENDPOINT from the environment or .env",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          cobra.NoArgs,
		RunE:          func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	root.CompletionOptions.DisableDefaultCmd = true
	c := &commandSet{Command: root, interactive: interactive, status: 2}
	catalog(c)
	return c
}

// bind infers the group, parameter struct and row type from the SDK signature.
func bind[G, P, T any, L ~[]*T](c *commandSet, name string, method func(*G, context.Context, *P, ...*tushare.RequestOption) (L, error)) {
	group := strings.TrimSuffix(reflect.TypeFor[G]().Name(), "API")
	if !c.ContainsGroup(group) {
		c.AddGroup(&cobra.Group{ID: group, Title: group + ":"})
	}
	fn := runtime.FuncForPC(reflect.ValueOf(method).Pointer()).Name()
	label := group + "." + fn[strings.LastIndexByte(fn, '.')+1:]
	cols := output.ColumnsOf(reflect.TypeFor[T]())
	cmd := &cobra.Command{Use: name, GroupID: group, Short: label, Args: cobra.NoArgs,
		Long: label + "\n\nAvailable fields:\n  " + strings.Join(cols.Names(), ", ") + "\n\nSee docs/api.md for API details and permissions."}
	var params P
	v := reflect.ValueOf(&params).Elem()
	for i := range v.NumField() {
		f := v.Type().Field(i)
		key, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if key == "-" {
			continue
		}
		flag := strings.ReplaceAll(key, "_", "-")
		value := v.Field(i)
		cmd.Flags().Func(flag, key+" ("+f.Type.String()+")", func(s string) error { return assign(value, s) })
	}
	var fields, format string
	var request tushare.RequestOption
	flags := cmd.Flags()
	flags.StringVarP(&format, "output", "o", "", "json, csv, table or tui (automatic if omitted)")
	flags.StringVar(&fields, "fields", "", "comma-separated result columns in display order")
	switch name {
	case "stock_company", "new_share", "trade_cal", "stock_st", "stock_hsgt", "bak_basic", "bak_daily", "report_rc", "cyq_perf", "stk_surv", "fund_adj", "fund_manager", "us_basic", "us_daily_adj":
		flags.UintVar(&request.MaxPages, "max-pages", 0, "stop after this many pages (0 for all)")
	}
	cmd.RunE = func(cmd *cobra.Command, _ []string) error {
		mode, err := resolve(format, flags.Changed("output"), c.interactive)
		if err != nil {
			return err
		}
		selected := cols
		if flags.Changed("fields") {
			selected, err = cols.Select(fields)
			if err != nil {
				return err
			}
			v.FieldByName("Fields").Set(reflect.ValueOf(selected.Names()))
		}
		c.config, err = credentials()
		if err != nil {
			return err
		}
		c.status = 1
		client, err := tushare.New(c.config)
		if err != nil {
			return err
		}
		receiver := reflect.ValueOf(client).Elem().FieldByName(group).Addr().Interface().(*G)
		rows, err := method(receiver, cmd.Context(), &params, &request)
		closed := client.Close()
		if err != nil {
			return err
		}
		if closed != nil {
			return closed
		}
		return selected.Render(cmd.Context(), cmd.OutOrStdout(), mode, name, rows)
	}
	c.AddCommand(cmd)
}

func resolve(format string, explicit, tty bool) (string, error) {
	if !explicit {
		if tty {
			return "tui", nil
		}
		return "json", nil
	}
	switch format {
	case "tui":
		if !tty {
			return "", errors.New("tui requires interactive input and output")
		}
	case "json", "csv", "table":
	default:
		return "", errors.New("choose json, csv, table or tui for --output")
	}
	return format, nil
}

func assign(v reflect.Value, s string) error {
	if v.Kind() == reflect.Pointer {
		v.Set(reflect.New(v.Type().Elem()))
		v = v.Elem()
	}
	switch v.Kind() {
	case reflect.String:
		v.SetString(s)
	case reflect.Int:
		n, err := strconv.ParseInt(s, 10, v.Type().Bits())
		if err != nil {
			return err
		}
		v.SetInt(n)
	case reflect.Float64:
		f, err := strconv.ParseFloat(s, 64)
		if err != nil || math.IsNaN(f) || math.IsInf(f, 0) {
			return errors.New("expected a finite number")
		}
		v.SetFloat(f)
	default:
		return fmt.Errorf("unsupported parameter %s", v.Type())
	}
	return nil
}
