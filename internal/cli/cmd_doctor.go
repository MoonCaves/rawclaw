package cli

import (
	"fmt"
	"io"
	"time"

	"github.com/MoonCaves/rawclaw/internal/archive"
	"github.com/spf13/cobra"
)

// policy: 2026-12-09 six hourly intervals per issue 305; see docs/design/decision-references.md#hourly-archive-push-health.
const timerPushWindow = 6 * time.Hour

func overduePush(last time.Time) error {
	if !last.IsZero() && time.Since(last) > timerPushWindow {
		return fmt.Errorf("archive push overdue: last successful archive push was %s (over %s ago). Run rawclaw archive push --timeout 0", stampLabel(last), timerPushWindow)
	}
	return nil
}

// Like Git maintenance, report the prior run at startup.
// Write before touching the network so even a timed-out clone leaves a receipt.
func warnOverduePush(w io.Writer, a *archive.Archive) {
	if err := overduePush(a.LastPush()); err != nil {
		fmt.Fprintln(w, err)
	}
}

// Homebrew doctor reports unhealthy checks by exit status. For this check,
// check_file_age supplies the marker age, missing-file and stdout conventions.
func newDoctorCmd() *cobra.Command {
	return &cobra.Command{
		Use:           "doctor",
		Short:         "Check this machine's archive push health offline",
		Long:          "Check the recorded last successful archive push. Exit nonzero when a configured archive has never pushed or its last push is more than six hours old.",
		Args:          cobra.NoArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			a, err := archive.Load()
			if err != nil {
				return err
			}
			out := cmd.OutOrStdout()
			if a == nil {
				fmt.Fprintln(out, "Archive disabled or not configured.")
				return nil
			}
			last := a.LastPush()
			err = overduePush(last)
			if last.IsZero() {
				err = fmt.Errorf("no successful archive push recorded. Run rawclaw archive push --timeout 0")
			}
			if err != nil {
				fmt.Fprintln(out, err)
				return err
			}
			fmt.Fprintf(out, "last successful archive push: %s\n", stampLabel(last))
			return nil
		},
	}
}
