<pre>
Updates all the Client-Credential resources identified by a list of ids or names with the options provided.

Usage:
  wbctl update client-credentials [flags]

Aliases:
  client-credentials, client-credential

Flags:
  -d, --dry-run   Only print the object that would be sent, without sending it.
  -h, --help      help for client-credentials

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
