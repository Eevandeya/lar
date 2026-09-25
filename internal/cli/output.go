package cli

import (
	"fmt"
	"io"

	"github.com/eevandeya/lar/internal/colors"
)

func printStatus(output io.Writer, machine string, online bool) error {
	var err error

	if online {
		_, err = fmt.Fprintf(output, "%s: %sonline%s\n", machine, colors.Green, colors.Reset)
	} else {
		_, err = fmt.Fprintf(output, "%s: %soffline%s\n", machine, colors.Red, colors.Reset)
	}

	return err
}

func printShutdownSuccess(output io.Writer, machine string) error {
	_, err := fmt.Fprintf(output, "%s: %sshutdown successful%s\n", machine, colors.Cyan, colors.Reset)
	return err
}

func printWakeRequestStatus(output io.Writer, machine string) error {
	_, err := fmt.Fprintf(output, "%s: %swake request sent%s\n", machine, colors.Blue, colors.Reset)
	return err
}
