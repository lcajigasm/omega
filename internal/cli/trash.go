package cli

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/lcajigasm/omega/internal/scheduler"
	trashbin "github.com/lcajigasm/omega/internal/trash"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func trashCmd() *cobra.Command {
	var empty, dry bool
	c := &cobra.Command{Use: "trash", Short: "Preview home Trash or permanently empty it with confirmation", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		p, err := trashbin.Preview(c.Context())
		if err != nil {
			return err
		}
		w := c.OutOrStdout()
		fmt.Fprintf(w, "Trash %q  volume %d\n", p.Path, p.Volume)
		var total int64
		for _, item := range p.Items {
			label := "modified"
			if item.Deleted {
				label = "deleted"
			}
			fmt.Fprintf(w, "%q  %d B  %s %s (%s ago)\n", item.Name, item.Bytes, label, item.Date.Format(time.RFC3339), time.Since(item.Date).Round(time.Second))
			total += item.Bytes
		}
		fmt.Fprintf(w, "%d items, %d B\n", len(p.Items), total)
		if !empty || dry || len(p.Items) == 0 {
			return nil
		}
		in, ok := c.InOrStdin().(*os.File)
		scheduled, _ := c.Flags().GetBool(strings.TrimPrefix(scheduler.FlagScheduled, "--"))
		if scheduled || os.Getenv(scheduler.EnvScheduled) != "" || !ok || !term.IsTerminal(int(in.Fd())) {
			return errors.New("emptying Trash requires an interactive terminal")
		}
		fmt.Fprint(w, "Permanently delete these items? Type EMPTY to confirm: ")
		line, err := bufio.NewReader(in).ReadString('\n')
		if err != nil || strings.TrimSpace(line) != "EMPTY" {
			return errors.New("emptying Trash cancelled")
		}
		return p.Empty(c.Context())
	}}
	c.Flags().BoolVar(&empty, "empty", false, "Permanently remove previewed items after confirmation")
	c.Flags().BoolVarP(&dry, "dry-run", "n", false, "Preview only")
	return c
}
