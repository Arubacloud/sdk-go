# SDK Configuration Options

The Aruba Cloud SDK for Go is configured using a fluent API that allows you to chain option setters to build a
client configuration. This guide details all available options, grouped by topic.

## Getting Started

<p>The easiest way to configure the client is by using <code>DefaultOptions</code>, which provides a
production-ready setup for the most common use case (Client Credentials authentication).</p>

<table>
  <thead>
    <tr>
      <th>Option Setter</th>
      <th>Description</th>
      <th>Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>DefaultOptions(clientID, clientSecret)</code></td>
      <td>Creates a standard configuration for the production environment using your API Client ID and Secret.</td>
      <td>This is the recommended starting point for most applications. It sets the production API and token URLs
      and configures authentication.</td>
    </tr>
    <tr>
      <td><code>NewOptions()</code></td>
      <td>Creates a new, empty configuration builder. You must manually configure all required settings,
      including authentication.</td>
      <td>Use this if you need complete control over the configuration from scratch.</td>
    </tr>
  </tbody>
</table>

## General Configuration

<table>
  <thead>
    <tr>
      <th>Option Setter</th>
      <th>Description</th>
      <th>Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>WithBaseURL(baseURL)</code></td>
      <td>Overrides the default Aruba Cloud API URL.</td>
      <td>The default is <code>https://api.arubacloud.com</code>. You should only change this if you need to
      target a different environment. Must use <code>https</code> (<code>http</code> is accepted only for
      <code>localhost</code>).</td>
    </tr>
    <tr>
      <td><code>WithDefaultBaseURL()</code></td>
      <td>A helper that sets the API URL to the production default.</td>
      <td>Called by <code>DefaultOptions()</code>.</td>
    </tr>
  </tbody>
</table>

## Authentication

<p>Authentication is a critical part of the configuration. You must choose <b>one</b> of the following methods.</p>

<table>
  <thead>
    <tr>
      <th>Option Setter</th>
      <th>Description</th>
      <th>Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>WithDefaultTokenManagerSchema(clientID, clientSecret)</code></td>
      <td>Configures standard Client Credentials auth with the default token issuer URL and no persistent
      caching. Called internally by <code>DefaultOptions()</code>.</td>
      <td>Use this when you want to reset the token manager to its factory defaults before applying
      selective overrides.</td>
    </tr>
    <tr>
      <td><code>WithClientCredentials(clientID, clientSecret)</code></td>
      <td><b>(Recommended)</b> Configures the SDK to use the OAuth2 Client Credentials flow. The SDK will
      automatically manage fetching and renewing the access token.</td>
      <td><b>Mutual Exclusion</b>: Cannot be used with <code>WithToken()</code> or
      <code>WithVaultCredentialsRepository()</code>. This is the standard and most secure method for
      service-to-service authentication.</td>
    </tr>
    <tr>
      <td><code>WithToken(token)</code></td>
      <td>Configures the SDK to use a static, pre-existing OAuth2 access token.</td>
      <td><b>Mutual Exclusion</b>: Cannot be used with any other authentication or token issuer option.<br/>
      <b>Warning</b>: The SDK will <b>not</b> renew this token. Once it expires, all API calls will fail. This method
      is only recommended for short-lived clients or simple, atomic scripts.</td>
    </tr>
    <tr>
      <td><code>WithVaultCredentialsRepository(...)</code></td>
      <td>Configures the SDK to fetch the <code>clientID</code> and <code>clientSecret</code> from a HashiCorp
      Vault instance. The SDK will then use these credentials to manage the access token.</td>
      <td><b>Mutual Exclusion</b>: Cannot be used with <code>WithClientCredentials()</code> or <code>WithToken()</code>.<br/>
      <b>Parameters</b>: <code>vaultURI</code>, <code>kvMount</code>, <code>kvPrefix</code>, <code>kvPath</code>, <code>namespace</code>,
      <code>rolePath</code>, <code>roleID</code>, <code>secretID</code>.</td>
    </tr>
    <tr>
      <td><code>WithTokenIssuerURL(url)</code></td>
      <td>Overrides the default URL for the OAuth2 token endpoint.</td>
      <td>The default is <code>https://mylogin.aruba.it/auth/realms/cmp-new-apikey/protocol/openid-connect/token</code>. You should only change this if you need to
      target a different authentication endpoint. Must use <code>https</code> (<code>http</code> is accepted only
      for <code>localhost</code>).</td>
    </tr>
    <tr>
      <td><code>WithSecurityScopes(scopes ...)</code></td>
      <td>Sets the security scopes to be claimed during authentication.</td>
      <td>Replaces any previously set scopes.</td>
    </tr>
    <tr>
      <td><code>WithAdditionalSecurityScopes(scopes ...)</code></td>
      <td>Appends additional security scopes to the existing list.</td>
      <td>Does not override existing scopes.</td>
    </tr>
  </tbody>
</table>

## Token Caching (Optional)

<p>For improved performance and resilience, the SDK can cache the access token to an external store. This is highly
recommended for production applications to avoid fetching a new token on every startup.</p>

<table>
  <thead>
    <tr>
      <th>Option Setter</th>
      <th>Description</th>
      <th>Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>WithRedisTokenRepositoryFromURI(redisURI)</code></td>
      <td>Configures a Redis instance as a persistent cache for the access token using a full URI.</td>
      <td><b>Mutual Exclusion</b>: Cannot be used with <code>WithFileTokenRepository...</code> options.<br/>
      The URI format is <code>redis://&lt;user&gt;:&lt;pass&gt;@&lt;host&gt;:&lt;port&gt;/&lt;db&gt;</code>; use
      <code>rediss://</code> for TLS. Keys are prefixed with <code>arubacloud-sdk-go:token:</code>.</td>
    </tr>
    <tr>
      <td><code>WithRedisTokenRepositoryFromStandardURI()</code></td>
      <td>Configures Redis caching using the standard local URI (<code>redis://localhost:6379/0</code>, no
      credentials, no TLS).</td>
      <td><b>Deprecated</b>: local development only. Does not set the expiration drift; pair with
      <code>WithStandardTokenExpirationDriftSeconds()</code> or use <code>WithStandardRedisTokenRepository()</code>.</td>
    </tr>
    <tr>
      <td><code>WithFileTokenRepositoryFromBaseDir(baseDir)</code></td>
      <td>Configures a local directory to store the access token in a JSON file.</td>
      <td><b>Mutual Exclusion</b>: Cannot be used with <code>WithRedisTokenRepository...</code> options. The directory
      is created with mode <code>0700</code> if missing. On Unix it must be owned by the current user and not writable
      by group or others, otherwise the SDK refuses to read or write tokens there. Token files are written
      atomically with mode <code>0600</code>.</td>
    </tr>
    <tr>
      <td><code>WithFileTokenRepositoryFromStandardBaseDir()</code></td>
      <td>Configures file caching in <code>arubacloud-sdk-go</code> under the user's cache directory
      (e.g. <code>&#126;/.cache</code> on Linux, <code>&#126;/Library/Caches</code> on macOS, <code>%LocalAppData%</code> on Windows).</td>
      <td>Same rules as <code>WithFileTokenRepositoryFromBaseDir</code>. Does not set the expiration drift; pair with
      <code>WithStandardTokenExpirationDriftSeconds()</code> or use <code>WithStandardFileTokenRepository()</code>.</td>
    </tr>
    <tr>
      <td><code>WithTokenExpirationDriftSeconds(seconds)</code></td>
      <td>Sets a safety buffer (in seconds) to treat a token as expired before it actually does.</td>
      <td>This prevents race conditions where the SDK uses a token that expires just before the API request
      completes. The default is 300 seconds (5 minutes). This option has no effect if a caching
      mechanism (Redis or File) is not configured.</td>
    </tr>
    <tr>
      <td><code>WithStandardTokenExpirationDriftSeconds()</code></td>
      <td>Sets the expiration drift to 300 seconds (5 minutes).</td>
      <td>Equivalent to <code>WithTokenExpirationDriftSeconds(300)</code>.</td>
    </tr>
    <tr>
      <td><code>WithStandardRedisTokenRepository()</code></td>
      <td>Helper to configure Redis caching on <code>localhost:6379</code> and sets the standard expiration
      drift (300s).</td>
      <td><b>Deprecated</b>: local development only.</td>
    </tr>
    <tr>
      <td><code>WithStandardFileTokenRepository()</code></td>
      <td>Helper to configure file caching in the user's cache directory and sets the standard expiration
      drift (300s).</td>
      <td>A convenient shortcut.</td>
    </tr>
  </tbody>
</table>

## Logging

<p>Logging is disabled by default.</p>

<table>
  <thead>
    <tr>
      <th>Option Setter</th>
      <th>Description</th>
      <th>Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>WithDefaultLogger()</code></td>
      <td>Resets the logger to the SDK default (no logs). Called by <code>DefaultOptions()</code>.</td>
      <td>Use this when you want to explicitly reset logging after having configured a custom logger.</td>
    </tr>
    <tr>
      <td><code>WithNoLogs()</code></td>
      <td>Disables all SDK logging.</td>
      <td>This is the default behavior.</td>
    </tr>
    <tr>
      <td><code>WithNativeLogger()</code></td>
      <td>Enables the SDK's built-in logger, which uses the standard <code>log</code> package.</td>
      <td>Useful for basic debugging.</td>
    </tr>
    <tr>
      <td><code>WithLoggerType(loggerType)</code></td>
      <td>A more general function to set the logger type.</td>
      <td><code>loggerType</code> can be <code>LoggerNoLog</code> or <code>LoggerNative</code>.</td>
    </tr>
    <tr>
      <td><code>WithCustomLogger(logger)</code></td>
      <td>Injects a custom logger that conforms to the <code>ports/logger.Logger</code> interface.</td>
      <td>Allows integration with your application's logging framework (e.g., Logrus, Zap). Setting this
      automatically sets the logger type to <code>loggerCustom</code>.</td>
    </tr>
  </tbody>
</table>

## HTTP Client Identity

<p>The SDK automatically sets a <code>User-Agent</code> header on every outbound request so that API access logs
can be attributed to the SDK version. By default the header value is <code>sdk-go@&lt;version&gt;</code>
(e.g. <code>sdk-go@1.0.0</code>), derived from the <code>aruba.Version</code> constant defined in
<code>pkg/aruba/version.go</code>.</p>

<table>
  <thead>
    <tr>
      <th>Option Setter</th>
      <th>Description</th>
      <th>Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>WithUserAgent(ua)</code></td>
      <td>Overrides the default <code>User-Agent</code> header value sent with every request.</td>
      <td>Use this when building a tool on top of the SDK and you want the API logs to show your tool's
      identity instead of (or in addition to) the raw SDK version. Example:
      <code>WithUserAgent("acloud-cli@1.0.0")</code>.</td>
    </tr>
    <tr>
      <td><code>WithTimeout(d)</code></td>
      <td>Sets the maximum duration of every API request, including reading the response body
      (<code>http.Client.Timeout</code>).</td>
      <td>The default is no timeout: requests are bounded only by the deadline of their
      <code>context.Context</code>. With <code>WithCustomHTTPClient</code>, the timeout is applied to a copy of
      the injected client, which is left unchanged. Example: <code>WithTimeout(60 * time.Second)</code>.</td>
    </tr>
  </tbody>
</table>

## Advanced / Custom Dependencies

<p>These options are for advanced use cases where you need to inject your own custom components into the SDK's
workflow.</p>

<table>
  <thead>
    <tr>
      <th>Option Setter</th>
      <th>Description</th>
      <th>Notes</th>
    </tr>
  </thead>
  <tbody>
    <tr>
      <td><code>WithCustomHTTPClient(client)</code></td>
      <td>Injects a pre-configured <code>*http.Client</code>.</td>
      <td>Useful for setting custom timeouts, transport, or other HTTP-level configurations.</td>
    </tr>
    <tr>
      <td><code>WithCustomMiddleware(middleware)</code></td>
      <td>Injects a custom middleware that conforms to the <code>ports/interceptor.Interceptor</code> interface.</td>
      <td>Allows you to add custom logic (like request/response logging or tracing) into the SDK's HTTP
      call chain. The SDK's authentication middleware will be automatically bound to the end of your
      custom middleware chain.</td>
    </tr>
  </tbody>
</table>

