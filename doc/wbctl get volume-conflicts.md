<pre>
Print a table of basic information about the Volume-Conflict resources identified by an optional list of resource ids. All resources printed if no ids provided.

Usage:
  wbctl get volume-conflicts [flags]

Aliases:
  volume-conflicts, volume-conflict, workspace-conflict, workspace-conflicts

Flags:
  -h, --help            help for volume-conflicts
  -o, --output string   The output format. One of: json, text. (default "text")
      --sort string     The sort column. Direction specified by appending '.asc' or '.desc' to the column name.

Global Flags:
  -m, --auth-mode string       Authentication mode. One of: device, pkce, <a href='wbctl get client-credentials.md'>client-credentials</a>. (default "device")
      --client-id string       The client-id to authenticate with the Workbench API ($WBCLIENTID).
      --client-secret string   The client-secret to authenticate with the Workbench API ($WBCLIENTSECRET).
  -e, --endpoint string        The Workbench API endpoint URL.
      --ignore-token-cache     Ignore token cache.
      --no-listen              Do not open a local port to listen for PKCE authentication.
      --organization string    The organization to authenticate with the Workbench API.
  -p, --profile string         The configuration profile to use. (default "Default")
  -v, --verbose                Log verbosity. Repeat option for increased levels of verbose output (-v, -vv, or -vvv).
</pre>
