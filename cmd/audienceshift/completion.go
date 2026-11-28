package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func runCompletion(args []string) {
	if len(args) == 0 {
		printCompletionUsage(os.Stdout)
		return
	}

	shell := strings.ToLower(strings.TrimSpace(args[0]))
	script, err := generateCompletion(shell)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n\n", err)
		printCompletionUsage(os.Stderr)
		os.Exit(1)
	}

	fmt.Print(script)
}

func printCompletionUsage(w io.Writer) {
	fmt.Fprintln(w, `Generate shell autocompletion script for AudienceShift.

Usage:
  audienceshift completion [bash|zsh|fish|powershell]

Installation:
  Bash:
    source <(audienceshift completion bash)
    # Or install permanently:
    audienceshift completion bash > /etc/bash_completion.d/audienceshift

  Zsh:
    # If shell completion is not already enabled:
    echo "autoload -U compinit; compinit" >> ~/.zshrc
    audienceshift completion zsh > "${fpath[1]}/_audienceshift"

  Fish:
    audienceshift completion fish > ~/.config/fish/completions/audienceshift.fish

  PowerShell:
    audienceshift completion powershell | Out-String | Invoke-Expression
    # Or add to your $PROFILE`)
}

func generateCompletion(shell string) (string, error) {
	switch shell {
	case "bash":
		return bashCompletion, nil
	case "zsh":
		return zshCompletion, nil
	case "fish":
		return fishCompletion, nil
	case "powershell", "ps", "pwsh":
		return powerShellCompletion, nil
	default:
		return "", fmt.Errorf("unsupported shell %q (supported: bash, zsh, fish, powershell)", shell)
	}
}

const bashCompletion = `# bash completion for audienceshift
_audienceshift_completion() {
    local cur prev words cword
    _init_completion || return

    local commands="server listen mock trigger verify version help completion"
    local presets="stripe:payment_intent.succeeded stripe:invoice.paid stripe:charge.refunded midtrans:settlement midtrans:pending midtrans:deny github:push github:pull_request.opened github:issues.opened slack:app_mention slack:slash_command shopify:orders.create shopify:app.uninstalled xendit:invoice.paid xendit:payment.succeeded gitlab:push gitlab:merge_request discord:interaction twilio:sms.received lemonsqueezy:order_created paddle:subscription_created razorpay:payment_captured"

    if [ $cword -eq 1 ]; then
        COMPREPLY=( $(compgen -W "${commands}" -- "${cur}") )
        return 0
    fi

    case "${words[1]}" in
        trigger)
            if [ $cword -eq 2 ]; then
                COMPREPLY=( $(compgen -W "${presets} -list --list" -- "${cur}") )
                return 0
            fi
            COMPREPLY=( $(compgen -W "--secret --path --duplicate --delay --corrupt" -- "${cur}") )
            return 0
            ;;
        listen)
            COMPREPLY=( $(compgen -W "--server --token --subdomain --headless --web --web-port --export --insecure --header --rate-limit" -- "${cur}") )
            return 0
            ;;
        mock)
            COMPREPLY=( $(compgen -W "--port --forward --headless --web --web-port --export --insecure --header" -- "${cur}") )
            return 0
            ;;
        server)
            COMPREPLY=( $(compgen -W "--addr --domain --token --cert --key --acme --acme-email --acme-cache --rate-limit --rate-burst" -- "${cur}") )
            return 0
            ;;
        verify)
            COMPREPLY=( $(compgen -W "--provider --secret --json" -- "${cur}") )
            return 0
            ;;
        completion)
            COMPREPLY=( $(compgen -W "bash zsh fish powershell" -- "${cur}") )
            return 0
            ;;
    esac
}
complete -F _audienceshift_completion audienceshift
`

const zshCompletion = `#compdef audienceshift

_audienceshift() {
    local -a commands
    commands=(
        'server:Start public tunnel relay server on VPS'
        'listen:Connect local service to tunnel and launch Webhook Studio'
        'mock:Start offline standalone webhook receiver'
        'trigger:Send simulated webhook preset to target'
        'verify:Run webhook signature and compliance test suite'
        'version:Show version information'
        'completion:Generate shell autocompletion script'
    )

    if (( CURRENT == 2 )); then
        _describe -t commands 'audienceshift commands' commands
        return
    fi

    case "$words[2]" in
        trigger)
            local -a presets
            presets=(
                'stripe:payment_intent.succeeded'
                'stripe:invoice.paid'
                'stripe:charge.refunded'
                'midtrans:settlement'
                'midtrans:pending'
                'midtrans:deny'
                'github:push'
                'github:pull_request.opened'
                'github:issues.opened'
                'slack:app_mention'
                'slack:slash_command'
                'shopify:orders.create'
                'shopify:app.uninstalled'
                'xendit:invoice.paid'
                'xendit:payment.succeeded'
                'gitlab:push'
                'gitlab:merge_request'
                'discord:interaction'
                'twilio:sms.received'
                'lemonsqueezy:order_created'
                'paddle:subscription_created'
                'razorpay:payment_captured'
            )
            _describe -t presets 'webhook presets' presets
            ;;
        listen)
            _arguments \
                '--server[Relay server WebSocket URL]' \
                '--token[Authentication token]' \
                '--subdomain[Requested subdomain]' \
                '--headless[Run without TUI]' \
                '--web[Launch embedded Web Studio]' \
                '--web-port[Port for Web Studio]' \
                '--export[Export recorded traces to file]' \
                '--insecure[Allow insecure local TLS]' \
                '--header[Add custom forwarding header]'
            ;;
        server)
            _arguments \
                '--addr[Listen address]' \
                '--domain[Base domain name]' \
                '--token[Auth secret token]' \
                '--rate-limit[Ingress rate limit req/s]' \
                '--rate-burst[Ingress rate burst capacity]'
            ;;
        completion)
            local -a shells
            shells=('bash' 'zsh' 'fish' 'powershell')
            _describe -t shells 'supported shells' shells
            ;;
    esac
}

_audienceshift "$@"
`

const fishCompletion = `# fish completion for audienceshift

complete -c audienceshift -f

# Subcommands
complete -c audienceshift -n "__fish_use_subcommand" -a server -d "Start public tunnel relay server on VPS"
complete -c audienceshift -n "__fish_use_subcommand" -a listen -d "Connect local service to tunnel"
complete -c audienceshift -n "__fish_use_subcommand" -a mock -d "Start offline standalone webhook receiver"
complete -c audienceshift -n "__fish_use_subcommand" -a trigger -d "Send simulated webhook preset"
complete -c audienceshift -n "__fish_use_subcommand" -a verify -d "Run webhook compliance test suite"
complete -c audienceshift -n "__fish_use_subcommand" -a completion -d "Generate shell completion script"
complete -c audienceshift -n "__fish_use_subcommand" -a version -d "Print version"

# Completion shells
complete -c audienceshift -n "__fish_seen_subcommand_from completion" -a "bash zsh fish powershell"

# Presets for trigger
complete -c audienceshift -n "__fish_seen_subcommand_from trigger" -a "stripe:payment_intent.succeeded stripe:invoice.paid stripe:charge.refunded midtrans:settlement midtrans:pending midtrans:deny github:push github:pull_request.opened github:issues.opened slack:app_mention slack:slash_command shopify:orders.create shopify:app.uninstalled xendit:invoice.paid xendit:payment.succeeded gitlab:push gitlab:merge_request discord:interaction twilio:sms.received lemonsqueezy:order_created paddle:subscription_created razorpay:payment_captured"

# Flags
complete -c audienceshift -n "__fish_seen_subcommand_from listen" -l server -d "Relay server WebSocket URL"
complete -c audienceshift -n "__fish_seen_subcommand_from listen" -l token -d "Auth token"
complete -c audienceshift -n "__fish_seen_subcommand_from listen" -l web -d "Launch embedded Web Studio"
complete -c audienceshift -n "__fish_seen_subcommand_from listen" -l headless -d "Run without TUI"
complete -c audienceshift -n "__fish_seen_subcommand_from listen" -l export -d "Export traces on exit"
complete -c audienceshift -n "__fish_seen_subcommand_from listen" -l insecure -d "Allow insecure local HTTPS"
complete -c audienceshift -n "__fish_seen_subcommand_from listen" -l header -d "Custom forwarding header"

complete -c audienceshift -n "__fish_seen_subcommand_from server" -l addr -d "Listen address"
complete -c audienceshift -n "__fish_seen_subcommand_from server" -l domain -d "Base domain name"
complete -c audienceshift -n "__fish_seen_subcommand_from server" -l token -d "Auth secret token"
complete -c audienceshift -n "__fish_seen_subcommand_from server" -l rate-limit -d "Rate limit req/s"
complete -c audienceshift -n "__fish_seen_subcommand_from server" -l rate-burst -d "Rate burst capacity"
`

const powerShellCompletion = `Register-ArgumentCompleter -Native -CommandName audienceshift -ScriptBlock {
    param($wordToComplete, $commandAst, $cursorPosition)

    $subcommands = @('server', 'listen', 'mock', 'trigger', 'verify', 'version', 'help', 'completion')
    $presets = @(
        'stripe:payment_intent.succeeded', 'stripe:invoice.paid', 'stripe:charge.refunded',
        'midtrans:settlement', 'midtrans:pending', 'midtrans:deny',
        'github:push', 'github:pull_request.opened', 'github:issues.opened',
        'slack:app_mention', 'slack:slash_command',
        'shopify:orders.create', 'shopify:app.uninstalled',
        'xendit:invoice.paid', 'xendit:payment.succeeded',
        'gitlab:push', 'gitlab:merge_request',
        'discord:interaction', 'twilio:sms.received',
        'lemonsqueezy:order_created', 'paddle:subscription_created', 'razorpay:payment_captured'
    )

    $elements = $commandAst.CommandElements
    if ($elements.Count -le 2) {
        $subcommands | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
        return
    }

    $subcmd = $elements[1].Extent.Text
    if ($subcmd -eq 'trigger') {
        if ($elements.Count -eq 3) {
            $presets | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
                [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
            }
            return
        }
    }

    if ($subcmd -eq 'completion') {
        @('bash', 'zsh', 'fish', 'powershell') | Where-Object { $_ -like "$wordToComplete*" } | ForEach-Object {
            [System.Management.Automation.CompletionResult]::new($_, $_, 'ParameterValue', $_)
        }
        return
    }
}
`
