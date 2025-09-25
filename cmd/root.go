package cmd

import (
	"fmt"
	"os"

	"github.com/Lxrdjss/GoTP4/internal/store"
	"github.com/spf13/cobra"
)

var st StorerWrapper

type StorerWrapper struct{ store.Storer }

func NewRootCmd() *cobra.Command {
	root := &cobra.Command{
		Use:   "crm",
		Short: "Mini CRM en CLI",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := store.LoadConfig()
			if err != nil {
				return err
			}
			s, err := store.NewStore(cfg)
			if err != nil {
				return err
			}
			st.Storer = s
			return nil
		},
		PersistentPostRunE: func(cmd *cobra.Command, args []string) error {
			if st.Storer != nil {
				return st.Close()
			}
			return nil
		},
	}

	root.AddCommand(newAddCmd(&st))
	root.AddCommand(newListCmd(&st))
	root.AddCommand(newUpdateCmd(&st))
	root.AddCommand(newDeleteCmd(&st))
	return root
}

func Execute() {
	if err := NewRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}