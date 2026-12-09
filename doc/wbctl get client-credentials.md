<pre>
Print a table of basic information about the Client-Credential resources identified by an optional list of resource ids or names. All resources printed if no ids or names provided.

Usage:
  wbctl get client-credentials [flags]

Aliases:
  client-credentials, client-credential

Flags:
  -h, --help            help for client-credentials
  -o, --output string   The output format. One of: json, text. (default "text")
      --sort string     The sort column. Direction specified by appending '.asc' or '.desc' to the column name.

Global Flags:
  -m, --auth-mode string       Authentication mode. One of: device, pkce, client-credentials. (default "device")
      --client-id string       The client-id to authenticate with the Workbench API ($WBCLIENTID).
      --client-secret string   The client-secret to authenticate with the Workbench API ($WBCLIENTSECRET).
  -e, --endpoint string        The Workbench API endpoint URL.
      --ignore-token-cache     Ignore token cache.
      --no-listen              Do not open a local port to listen for PKCE authentication.
      --organization string    The organization to authenticate with the Workbench API.
  -p, --profile string         The configuration profile to use. (default "Default")
  -v, --verbose                Log verbosity. Repeat option for increased levels of verbose output (-v, -vv, or -vvv).
</pre>
