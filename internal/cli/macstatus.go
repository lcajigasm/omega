package cli

import (
	"context"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/lcajigasm/omega/internal/i18n"
	"github.com/lcajigasm/omega/internal/macos"
	"github.com/lcajigasm/omega/internal/ui"
)

func loadInventoryContext(ctx context.Context, sections ...string) (*macos.Inventory, error) {
	for _, s := range sections {
		if s != "login" && s != "background" {
			return nil, fmt.Errorf("unsupported startup section %s", s)
		}
	}
	p, err := macos.LoadPolicy()
	if err != nil {
		return nil, err
	}
	return macos.StartupReview(ctx, p)
}

var statusInventory = macos.StatusInventory

func macStatus(cmd *cobra.Command, _ []string) error {
	w := cmd.OutOrStdout()
	r := ui.NewReport(w)
	r.Title(macPath(cmd), i18n.T("cmd.mac_status"))
	checks := macAccessChecks()
	printAccess(w, checks)
	if accessNotReady(checks) > 0 {
		r.Hint("omega mac access --check")
	}
	p, err := macos.LoadPolicy()
	if err != nil {
		return err
	}
	inv, err := statusInventory(p)
	if err != nil {
		return err
	}
	if inv.NoBTM {
		macNoticeTo(w, r, ui.MarkWarn, "sfltool · "+i18n.T("mac.status_partial")+" · omega mac review health --report")
	}
	if inv.NoTCC {
		key := "mac.no_tcc"
		if inv.UserTCCKind == macos.UserTCCSealed {
			key = "mac.no_tcc_sealed"
		}
		macNoticeTo(w, r, ui.MarkWarn, i18n.T(key))
	}
	if inv.NoSystemTCC {
		macNoticeTo(w, r, ui.MarkWarn, "/Library/Application Support/com.apple.TCC · "+i18n.T("mac.status_partial"))
	}
	printStatus(w, inv)
	return nil
}

func sharedMacReview(value any) any { return macos.SharedReview(value) }
