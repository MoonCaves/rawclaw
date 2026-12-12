package cli

import (
	"errors"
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
		return fmt.Errorf("archive push check overdue: last completed local check was %s (over %s ago). Run rawclaw archive push --timeout 0", stampLabel(last), timerPushWindow)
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
		Short:         "Check when this machine last checked the selected archive for work",
		Long:          "Read the last completed local push check for the selected archive. Exit nonzero when no check is recorded or the check is over six hours old. Idle checks can finish offline.",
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
				err = errors.New("No check recorded yet for this archive. Run rawclaw archive push")
			}
			if err != nil {
				fmt.Fprintln(out, err)
				return ExitError{Code: 1}
			}
			fmt.Fprintf(out, "Last completed local push check: %s\n", stampLabel(last))
			return nil
		},
	}
}
