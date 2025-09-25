package cmd

import (
	"fmt"
	"strconv"

	"github.com/spf13/cobra"
)

func newDeleteCmd(st *StorerWrapper) *cobra.Command {
	return &cobra.Command{
		Use:   "delete <id>",
		Short: "Supprimer un contact",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			id64, _ := strconv.ParseUint(args[0], 10, 0)
			if err := st.Delete(uint(id64)); err != nil {
				return err
			}
			fmt.Printf("🗑️  Supprimé: #%s\n", args[0])
			return nil
		},
	}
}