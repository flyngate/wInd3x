package main

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"github.com/freemyipod/wInd3x/pkg/dfu"
)

var stateFix bool

var stateCmd = &cobra.Command{
	Use:   "state",
	Short: "Report the DFU state of a connected device",
	Long: "Reports GETSTATE/GETSTATUS for a device in DFU mode. With --fix, a device " +
		"in dfuERROR is recovered to dfuIDLE with CLRSTATUS (which is valid in dfuERROR).",
	Args: cobra.ExactArgs(0),
	RunE: func(cmd *cobra.Command, args []string) error {
		app, err := newDFUNoExploit()
		if err != nil {
			return err
		}
		defer app.Close()

		if err := app.Usb.SetControlTimeout(5 * time.Second); err != nil {
			return fmt.Errorf("set control timeout: %w", err)
		}

		state, err := dfu.GetState(app.Usb)
		if err != nil {
			return fmt.Errorf("GETSTATE: %w", err)
		}
		fmt.Printf("GETSTATE -> %s (%d)\n", state, state)

		status, err := dfu.GetStatus(app.Usb)
		if err != nil {
			return fmt.Errorf("GETSTATUS: %w", err)
		}
		fmt.Printf("GETSTATUS -> state=%s err=%d timeout=%v\n", status.State, status.Err, status.Timeout)

		if state == dfu.StateError && stateFix {
			fmt.Println("dfuERROR: sending CLRSTATUS to recover to dfuIDLE...")
			if err := dfu.ClearStatus(app.Usb); err != nil {
				return fmt.Errorf("CLRSTATUS: %w", err)
			}
			state, err = dfu.GetState(app.Usb)
			if err != nil {
				return fmt.Errorf("GETSTATE after CLRSTATUS: %w", err)
			}
			fmt.Printf("GETSTATE after CLRSTATUS -> %s (%d)\n", state, state)
		}
		return nil
	},
}
