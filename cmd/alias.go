package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yuranqiu/cfpctl/internal/ui"
)

func init() {
	upcomingCmd.Aliases = []string{"up"}
	timelineCmd.Aliases = []string{"tl"}
	searchCmd.Aliases = []string{"s"}
	watchCmd.Aliases = []string{"w"}

	// Shell completion help command
	completionHelpCmd := &cobra.Command{
		Use:   "completion-help",
		Short: "Show shell completion setup instructions",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println()
			fmt.Println(ui.TitleStyle.Render("🐚 Shell Completion Setup"))
			fmt.Println()
			fmt.Println(ui.HeaderStyle.Render("Bash:"))
			fmt.Println("  cfpctl completion bash > /etc/bash_completion.d/cfpctl")
			fmt.Println("  # or add to ~/.bashrc:")
			fmt.Println("  source <(cfpctl completion bash)")
			fmt.Println()
			fmt.Println(ui.HeaderStyle.Render("Zsh:"))
			fmt.Println("  cfpctl completion zsh > \"${fpath[1]}/_cfpctl\"")
			fmt.Println("  # or add to ~/.zshrc:")
			fmt.Println("  source <(cfpctl completion zsh)")
			fmt.Println()
			fmt.Println(ui.HeaderStyle.Render("Fish:"))
			fmt.Println("  cfpctl completion fish > ~/.config/fish/completions/cfpctl.fish")
			fmt.Println("  # or:")
			fmt.Println("  cfpctl completion fish | source")
			fmt.Println()
			fmt.Println(ui.HeaderStyle.Render("PowerShell:"))
			fmt.Println("  cfpctl completion powershell | Out-String | Invoke-Expression")
			fmt.Println("  # To persist, add to your profile:")
			fmt.Println("  cfpctl completion powershell >> $PROFILE")
			fmt.Println()
			fmt.Println(ui.DimStyle.Render("Aliases: up=upcoming, tl=timeline, s=search, w=watch, wl=watchlist"))
			fmt.Println()
		},
	}
	rootCmd.AddCommand(completionHelpCmd)
}
