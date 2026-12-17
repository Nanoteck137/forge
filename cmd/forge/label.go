package main

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/nanoteck137/forge/forgejo"
	"github.com/nanoteck137/forge/output"
	"github.com/nanoteck137/forge/service"
	"github.com/spf13/cobra"
)

var (
	labelName        string
	labelColor       string
	labelDescription string

	labelNewName   string
	labelPreset    string
	labelDryRun    bool
	labelDeleteYes bool
)

var labelCmd = &cobra.Command{
	Use:   "label",
	Short: "Manage repository labels",
}

var labelListCmd = &cobra.Command{
	Use:   "list",
	Short: "List labels",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		labels, err := service.ListLabels(service.ListLabelsInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
		})
		if err != nil {
			return output.Wrap(err, "listing labels")
		}

		if cfg.JSON {
			if labels == nil {
				labels = []forgejo.Label{}
			}
			return output.WriteJSON(os.Stdout, labels)
		}

		if len(labels) == 0 {
			fmt.Println("No labels found")
			return nil
		}

		writer := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(writer, "NAME\tCOLOR\tDESCRIPTION")
		for _, label := range labels {
			fmt.Fprintf(writer, "%s\t#%s\t%s\n", label.Name, strings.TrimPrefix(label.Color, "#"), label.Description)
		}
		_ = writer.Flush()

		return nil
	},
}

var labelCreateCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a label",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "create label", map[string]any{
				"repo":        owner + "/" + repo,
				"name":        labelName,
				"color":       labelColor,
				"description": labelDescription,
			})
		}

		label, err := service.CreateLabel(service.CreateLabelInput{
			Server:      cfg.Server,
			Token:       cfg.Token,
			Owner:       owner,
			Repo:        repo,
			Name:        labelName,
			Color:       labelColor,
			Description: labelDescription,
		})
		if err != nil {
			return output.Wrap(err, "creating label")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, label)
		}

		fmt.Printf("✓ Created label %s\n", label.Name)
		return nil
	},
}

var labelEditCmd = &cobra.Command{
	Use:   "edit <name>",
	Short: "Edit a label",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		var newName *string
		if cmd.Flags().Changed("name") {
			if labelNewName == "" {
				return output.Usagef("--name cannot be empty")
			}
			newName = &labelNewName
		}

		var color *string
		if cmd.Flags().Changed("color") {
			color = &labelColor
		}

		var description *string
		if cmd.Flags().Changed("description") {
			description = &labelDescription
		}

		if newName == nil && color == nil && description == nil {
			return output.Usagef("no changes requested")
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "edit label", map[string]any{
				"repo":        owner + "/" + repo,
				"name":        args[0],
				"new_name":    newName,
				"color":       color,
				"description": description,
			})
		}

		label, err := service.EditLabel(service.EditLabelInput{
			Server:      cfg.Server,
			Token:       cfg.Token,
			Owner:       owner,
			Repo:        repo,
			Name:        args[0],
			NewName:     newName,
			Color:       color,
			Description: description,
		})
		if err != nil {
			return output.Wrap(err, "editing label")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, label)
		}

		fmt.Printf("✓ Updated label %s\n", label.Name)
		return nil
	},
}

var labelDeleteCmd = &cobra.Command{
	Use:   "delete <name>",
	Short: "Delete a label",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		dryRun, _ := cmd.Flags().GetBool("dry-run")
		if dryRun {
			return writeDryRun(cfg, "delete label", map[string]any{
				"repo": owner + "/" + repo,
				"name": args[0],
			})
		}

		if err := confirmAction(labelDeleteYes, fmt.Sprintf("Delete label %q?", args[0])); err != nil {
			return err
		}

		if err := service.DeleteLabel(service.DeleteLabelInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Name:   args[0],
		}); err != nil {
			return output.Wrap(err, "deleting label")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, map[string]any{
				"deleted": true,
				"name":    args[0],
			})
		}

		fmt.Printf("✓ Deleted label %s\n", args[0])
		return nil
	},
}

var labelInitCmd = &cobra.Command{
	Use:   "init",
	Short: "Create a standard label set",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg := resolveConfig(cmd)

		if err := service.ValidateTokens(cfg.Server, cfg.Token, ""); err != nil {
			return err
		}

		owner, repo, err := requireRepo(cfg)
		if err != nil {
			return err
		}

		result, err := service.InitLabels(service.InitLabelsInput{
			Server: cfg.Server,
			Token:  cfg.Token,
			Owner:  owner,
			Repo:   repo,
			Preset: labelPreset,
			DryRun: labelDryRun,
		})
		if err != nil {
			return output.Wrap(err, "initializing labels")
		}

		if cfg.JSON {
			return output.WriteJSON(os.Stdout, result)
		}

		action := "Created"
		if labelDryRun {
			action = "Would create"
		}

		for _, label := range result.Created {
			fmt.Printf("%s %s\n", action, label.Name)
		}
		if len(result.Created) == 0 {
			fmt.Println("All preset labels already exist")
		}

		return nil
	},
}

func init() {
	labelCreateCmd.Flags().StringVarP(&labelName, "name", "n", "", "Label name")
	labelCreateCmd.Flags().StringVarP(&labelColor, "color", "c", "", "Label color (hex)")
	labelCreateCmd.Flags().StringVarP(&labelDescription, "description", "d", "", "Label description")
	labelCreateCmd.Flags().Bool("dry-run", false, "Show the create request without applying it")

	labelEditCmd.Flags().StringVarP(&labelNewName, "name", "n", "", "New label name")
	labelEditCmd.Flags().StringVarP(&labelColor, "color", "c", "", "New label color (hex)")
	labelEditCmd.Flags().StringVarP(&labelDescription, "description", "d", "", "New label description")
	labelEditCmd.Flags().Bool("dry-run", false, "Show the edit request without applying it")

	labelDeleteCmd.Flags().BoolVarP(&labelDeleteYes, "yes", "y", false, "Skip confirmation")
	labelDeleteCmd.Flags().Bool("dry-run", false, "Show the delete request without applying it")

	labelInitCmd.Flags().StringVar(&labelPreset, "preset", "standard", "Label preset (standard)")
	labelInitCmd.Flags().BoolVar(&labelDryRun, "dry-run", false, "Show what would be created")

	labelCmd.AddCommand(labelListCmd)
	labelCmd.AddCommand(labelCreateCmd)
	labelCmd.AddCommand(labelEditCmd)
	labelCmd.AddCommand(labelDeleteCmd)
	labelCmd.AddCommand(labelInitCmd)

	rootCmd.AddCommand(labelCmd)
}
