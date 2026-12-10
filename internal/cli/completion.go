package cli

import (
	"bytes"

	"github.com/spf13/cobra"

	"github.com/JoanathanPS/s247cli/internal/dc"
	"github.com/JoanathanPS/s247cli/internal/output"
)

// newCompletionCmd prints shell completion scripts (Cobra's generator).
// The scripts go to stdout as plain text, not JSON: they are meant to be
// sourced or saved.
func newCompletionCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "completion",
		Short: "Print a shell completion script (bash, zsh, PowerShell, fish)",
		Long: `Print a tab-completion script for your shell on stdout. It completes commands,
flags, --dc and -o values.

bash:
  Try it in this shell:   source <(s247cli completion bash)
  Install for good (needs the bash-completion package):
    Linux:  s247cli completion bash | sudo tee /etc/bash_completion.d/s247cli
    macOS:  s247cli completion bash > "$(brew --prefix)/etc/bash_completion.d/s247cli"

zsh:
  Once, if completion is not on yet:  echo "autoload -U compinit; compinit" >> ~/.zshrc
  Try it in this shell:   source <(s247cli completion zsh)
  Install for good:       s247cli completion zsh > "${fpath[1]}/_s247cli"
  Then start a new shell.

PowerShell:
  Try it in this session:  s247cli completion powershell | Out-String | Invoke-Expression
  Install for good: add that line to your profile (path in $PROFILE):
    s247cli completion powershell | Out-String | Add-Content $PROFILE
    (add it only once; create the profile with: New-Item -Force -ItemType File $PROFILE)

fish:
  s247cli completion fish > ~/.config/fish/completions/s247cli.fish`,
		Example: `  s247cli completion bash
  s247cli completion zsh > "${fpath[1]}/_s247cli"
  s247cli completion powershell | Out-String | Invoke-Expression`,
		Args:                  cobra.NoArgs,
		RunE:                  func(c *cobra.Command, _ []string) error { return c.Help() },
		DisableFlagsInUseLine: true,
	}
	gen := func(shell string, run func(root *cobra.Command, w *cobra.Command) error) *cobra.Command {
		var out string
		sub := &cobra.Command{
			Use:   shell,
			Short: "Print the " + shell + " completion script",
			Long:  "Print the " + shell + " completion script on stdout, or write it with --out FILE.\n\n" + outNote,
			Example: "  s247cli completion " + shell + "\n  s247cli completion " + shell + " --out s247cli-completion." + shell +
				"\n  # In Windows PowerShell 5.1, \">\" writes UTF-16: use --out instead",
			Args: cobra.NoArgs,
			RunE: func(c *cobra.Command, _ []string) error {
				if !c.Flags().Changed("out") {
					return run(c.Root(), c)
				}
				var buf bytes.Buffer
				c.SetOut(&buf)
				err := run(c.Root(), c)
				c.SetOut(nil)
				if err != nil {
					return err
				}
				return emitDocument(c, a.renderer(c), buf.Bytes(), shell+"-completion", out)
			},
		}
		sub.Flags().StringVar(&out, "out", "", outFlagHelp)
		return apiDoc(sub, "", "", "a "+shell+" script as plain text on stdout (not JSON), or in --out FILE (nothing on stdout; stderr gets a confirmation)")
	}
	cmd.AddCommand(
		gen("bash", func(r, c *cobra.Command) error { return r.GenBashCompletionV2(c.OutOrStdout(), true) }),
		gen("zsh", func(r, c *cobra.Command) error { return r.GenZshCompletion(c.OutOrStdout()) }),
		gen("powershell", func(r, c *cobra.Command) error { return r.GenPowerShellCompletionWithDesc(c.OutOrStdout()) }),
		gen("fish", func(r, c *cobra.Command) error { return r.GenFishCompletion(c.OutOrStdout(), true) }),
	)
	return cmd
}

// registerFlagCompletions teaches the shell the values of --dc and -o.
func registerFlagCompletions(root *cobra.Command) {
	_ = root.RegisterFlagCompletionFunc("dc", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		var out []string
		for _, d := range dc.All() {
			out = append(out, d.Code+"\t"+d.Name)
		}
		return out, cobra.ShellCompDirectiveNoFileComp
	})
	_ = root.RegisterFlagCompletionFunc("output", func(*cobra.Command, []string, string) ([]string, cobra.ShellCompDirective) {
		return append([]string(nil), output.Formats...), cobra.ShellCompDirectiveNoFileComp
	})
}
