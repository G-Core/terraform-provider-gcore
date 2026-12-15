---
page_title: "gcore_cdn_rule_template Resource - Gcore"
subcategory: ""
description: |-
  CDN rule templates define reusable rule configurations that can be applied across multiple CDN resources for consistent caching, delivery, and security policies.
---

# gcore_cdn_rule_template (Resource)

CDN rule templates define reusable rule configurations that can be applied across multiple CDN resources for consistent caching, delivery, and security policies.

## Example Usage

```terraform
resource "gcore_cdn_rule_template" "example_cdn_rule_template" {
  rule = "/folder/images/*.png"
  rule_type = 0
  name = "All images template"
  options = {
    allowed_http_methods = {
      enabled = true
      value = ["GET", "POST"]
    }
    brotli_compression = {
      enabled = true
      value = ["text/html", "text/plain"]
    }
    browser_cache_settings = {
      enabled = true
      value = "3600s"
    }
    cache_http_headers = {
      enabled = false
      value = ["vary", "content-length", "last-modified", "connection", "accept-ranges", "content-type", "content-encoding", "etag", "cache-control", "expires", "keep-alive", "server"]
    }
    cors = {
      enabled = true
      value = ["example.com", "example.org"]
      always = true
    }
    country_acl = {
      enabled = true
      excepted_values = ["GB", "DE"]
      policy_type = "allow"
    }
    disable_cache = {
      enabled = true
      value = false
    }
    disable_proxy_force_ranges = {
      enabled = true
      value = true
    }
    edge_cache_settings = {
      enabled = true
      custom_values = {
        "100" = "43200s"
      }
      default = "321669910225"
      value = "43200s"
    }
    fastedge = {
      enabled = true
      on_request_body = {
        app_id = "1001"
        enabled = true
        execute_on_edge = true
        execute_on_shield = false
        interrupt_on_error = true
      }
      on_request_headers = {
        app_id = "1001"
        enabled = true
        execute_on_edge = true
        execute_on_shield = false
        interrupt_on_error = true
      }
      on_request_headers_after_cache = {
        app_id = "1001"
        enabled = true
        execute_on_edge = true
        execute_on_shield = false
        interrupt_on_error = true
      }
      on_response_body = {
        app_id = "1001"
        enabled = true
        execute_on_edge = true
        execute_on_shield = false
        interrupt_on_error = true
      }
      on_response_headers = {
        app_id = "1001"
        enabled = true
        execute_on_edge = true
        execute_on_shield = false
        interrupt_on_error = true
      }
    }
    fetch_compressed = {
      enabled = true
      value = false
    }
    follow_origin_redirect = {
      codes = [302, 308]
      enabled = true
    }
    force_return = {
      body = "http://example.com/redirect_address"
      code = 301
      enabled = true
      time_interval = {
        end_time = "20:00"
        start_time = "09:00"
        time_zone = "CET"
      }
    }
    forward_host_header = {
      enabled = false
      value = false
    }
    gzip_on = {
      enabled = true
      value = true
    }
    host_header = {
      enabled = true
      value = "example.com"
    }
    ignore_cookie = {
      enabled = true
      value = true
    }
    ignore_query_string = {
      enabled = true
      value = false
    }
    image_stack = {
      enabled = true
      avif_enabled = true
      png_lossless = true
      quality = 80
      webp_enabled = false
    }
    ip_address_acl = {
      enabled = true
      excepted_values = ["192.0.2.20/32"]
      policy_type = "deny"
    }
    limit_bandwidth = {
      enabled = true
      limit_type = "static"
      buffer = 200
      speed = 100
    }
    proxy_cache_key = {
      enabled = true
      value = "$scheme$uri"
    }
    proxy_cache_methods_set = {
      enabled = true
      value = false
    }
    proxy_connect_timeout = {
      enabled = true
      value = "4s"
    }
    proxy_read_timeout = {
      enabled = true
      value = "10s"
    }
    query_params_blacklist = {
      enabled = true
      value = ["some", "blacklisted", "query"]
    }
    query_params_whitelist = {
      enabled = true
      value = ["some", "whitelisted", "query"]
    }
    query_string_forwarding = {
      enabled = true
      forward_from_file_types = ["m3u8", "mpd"]
      forward_to_file_types = ["ts", "mp4"]
      forward_except_keys = ["debug_info"]
      forward_only_keys = ["auth_token", "session_id"]
    }
    redirect_http_to_https = {
      enabled = true
      value = true
    }
    redirect_https_to_http = {
      enabled = false
      value = true
    }
    referrer_acl = {
      enabled = true
      excepted_values = ["example.com", "*.example.org"]
      policy_type = "deny"
    }
    response_headers_hiding_policy = {
      enabled = true
      excepted = ["my-header"]
      mode = "hide"
    }
    rewrite = {
      body = "/(.*) /additional_path/$1"
      enabled = true
      flag = "break"
    }
    secure_key = {
      enabled = true
      key = "secretkey"
      type = 2
    }
    slice = {
      enabled = true
      value = true
    }
    sni = {
      custom_hostname = "custom.example.com"
      enabled = true
      sni_type = "custom"
    }
    stale = {
      enabled = true
      value = ["http_404", "http_500"]
    }
    static_response_headers = {
      enabled = true
      value = [{
        name = "X-Example"
        value = ["Value_1"]
        always = true
      }, {
        name = "X-Example-Multiple"
        value = ["Value_1", "Value_2", "Value_3"]
        always = false
      }]
    }
    static_headers = {
      enabled = true
      value = {
        X-Example = "Value_1"
        X-Example-Multiple = ["Value_2", "Value_3"]
      }
    }
    static_request_headers = {
      enabled = true
      value = {
        Header-One = "Value 1"
        Header-Two = "Value 2"
      }
    }
    user_agent_acl = {
      enabled = true
      excepted_values = ["UserAgent Value", "~*.*bot.*", ""]
      policy_type = "allow"
    }
    waap = {
      enabled = true
      value = true
    }
    websockets = {
      enabled = true
      value = true
    }
  }
  override_origin_protocol = "HTTPS"
  weight = 1
}
```

## Turning options off

Removing an option from `options`, or removing the whole `options` block, does not turn the option off. The rule template keeps the option's current setting, and the plan shows no changes. To turn an option off, keep it in the configuration and set `enabled = false`:

```terraform
resource "gcore_cdn_rule_template" "example" {
  name      = "Images"
  rule      = "/images/*"
  rule_type = 0

  options = {
    gzip_on = {
      enabled = false
      value   = true
    }
  }
}
```

## Attributes the API fills in

The API sets `weight` when the configuration leaves it out. Removing `weight` from the configuration does not reset it. The rule template keeps the current value, and the plan shows no changes. To change the value, set `weight` in the configuration.

<!-- schema generated by tfplugindocs -->
## Schema

### Required

- `rule` (String) Path to the file or folder for which the rule will be applied.

The rule is applied if the requested URI matches the rule path.

We add a leading forward slash to any rule path. Specify a path without a forward slash.
- `rule_type` (Number) Rule type.

Possible values:
- **Type 0** - Regular expression. Must start with '^/' or '/'.
- **Type 1** - Regular expression. Note that for this rule type we automatically add / to each rule pattern before your regular expression. This type is **legacy**, please use Type 0.

### Optional

- `name` (String) Rule template name.
- `options` (Attributes) List of options that can be configured for the rule.

In case of `null` value the option is not added to the rule.
Option inherits its value from the CDN resource settings. (see [below for nested schema](#nestedatt--options))
- `override_origin_protocol` (String) Sets a protocol other than the one specified in the CDN resource settings to connect to the origin.

Possible values:
- **HTTPS** - CDN servers connect to origin via HTTPS protocol.
- **HTTP** - CDN servers connect to origin via HTTP protocol.
- **MATCH** - Connection protocol is chosen automatically; in this case, content on origin source should be available for the CDN both through HTTP and HTTPS protocols.
- **null** - `originProtocol` setting is inherited from the CDN resource settings.

If an enabled origin among the origins this rule pulls from is bound to a Gcore Object Storage (`s3_type` is `gcore`), HTTPS is used regardless of this setting.
Available values: "HTTPS", "HTTP", "MATCH".
- `weight` (Number) Rule execution order: from lowest (1) to highest.

If requested URI matches multiple rules, the one higher in the order of the rules will be applied.

### Read-Only

- `client` (Number) Client ID
- `default` (Boolean) Defines whether the template is a system template developed for common cases. System templates are available to all customers.

Possible values:
- **true** - Template is a system template and cannot be changed by a user.
- **false** - Template is a custom template and can be changed by a user.
- `deleted` (Boolean) Defines whether the template has been deleted.

Possible values:
- **true** - Template has been deleted.
- **false** - Template has not been deleted.
- `id` (Number) Rule template ID.
- `template` (Boolean) Determines whether the rule is a template.

<a id="nestedatt--options"></a>
### Nested Schema for `options`

Optional:

- `allowed_http_methods` (Attributes) HTTP methods allowed for content requests from the CDN. (see [below for nested schema](#nestedatt--options--allowed_http_methods))
- `brotli_compression` (Attributes) Compresses content with Brotli on the CDN side. CDN servers will request only uncompressed content from the origin.

Notes:

1. CDN only supports "Brotli compression" when the "origin shielding" feature is activated.
2. If a precache server is not active for a CDN resource, no compression occurs, even if the option is enabled.
3. `brotli_compression` is not supported with `fetch_compressed` or `slice` options enabled.
4. `fetch_compressed` option in CDN resource settings overrides `brotli_compression` in rules. If you enabled `fetch_compressed` in CDN resource and want to enable `brotli_compression` in a rule, you must specify `fetch_compressed:false` in the rule. (see [below for nested schema](#nestedatt--options--brotli_compression))
- `browser_cache_settings` (Attributes) Cache expiration time for users browsers in seconds.

Cache expiration time is applied to the following response codes: 200, 201, 204, 206, 301, 302, 303, 304, 307, 308.

Responses with other codes will not be cached. (see [below for nested schema](#nestedatt--options--browser_cache_settings))
- `cache_http_headers` (Attributes, Deprecated) **Legacy option**. Use the `response_headers_hiding_policy` option instead.

HTTP Headers that must be included in the response. (see [below for nested schema](#nestedatt--options--cache_http_headers))
- `cors` (Attributes) Enables or disables CORS (Cross-Origin Resource Sharing) header support.

CORS header support allows the CDN to add the Access-Control-Allow-Origin header to a response to a browser. (see [below for nested schema](#nestedatt--options--cors))
- `country_acl` (Attributes) Enables control access to content for specified countries. (see [below for nested schema](#nestedatt--options--country_acl))
- `disable_cache` (Attributes, Deprecated) **Legacy option**. Use the `edge_cache_settings` option instead.

Allows the complete disabling of content caching. (see [below for nested schema](#nestedatt--options--disable_cache))
- `disable_proxy_force_ranges` (Attributes) Allows 206 responses regardless of the settings of an origin source. (see [below for nested schema](#nestedatt--options--disable_proxy_force_ranges))
- `edge_cache_settings` (Attributes) Cache expiration time for CDN servers.

`value` and `default` fields cannot be used simultaneously. (see [below for nested schema](#nestedatt--options--edge_cache_settings))
- `fastedge` (Attributes) Allows to configure FastEdge app to be called on different request/response stages.

Note: When enabled is true, at least one of `on_request_headers`, `on_request_headers_after_cache`, `on_request_body`, `on_response_headers`, or `on_response_body` must be specified.

Only one FastEdge application can be attached to each stage. To run more logic on one stage, combine it into one application. The same application can be attached to more than one stage. (see [below for nested schema](#nestedatt--options--fastedge))
- `fetch_compressed` (Attributes) Makes the CDN request compressed content from the origin.

The origin server should support compression. CDN servers will not decompress your content even if a user browser does not accept compression.

Notes:

1. `fetch_compressed` is not supported with `gzipON` or `brotli_compression` or `slice` options enabled.
2. `fetch_compressed` overrides `gzipON` and `brotli_compression` in rule. If you enable it in CDN resource and want to use `gzipON` and `brotli_compression` in a rule, you have to specify `"fetch_compressed": false` in the rule. (see [below for nested schema](#nestedatt--options--fetch_compressed))
- `follow_origin_redirect` (Attributes) Enables redirection from origin.
If the origin server returns a redirect, the option allows the CDN to pull the requested content from the origin server that was returned in the redirect. (see [below for nested schema](#nestedatt--options--follow_origin_redirect))
- `force_return` (Attributes) Applies custom HTTP response codes for CDN content.

The following codes are reserved by our system and cannot be specified in this option: 408, 444, 477, 494, 495, 496, 497, 499. (see [below for nested schema](#nestedatt--options--force_return))
- `forward_host_header` (Attributes) Forwards the Host header from a end-user request to an origin server.

`hostHeader` and `forward_host_header` options cannot be enabled simultaneously. (see [below for nested schema](#nestedatt--options--forward_host_header))
- `gzip_on` (Attributes) Compresses content with gzip on the CDN end. CDN servers will request only uncompressed content from the origin.

Notes:

1. Compression with gzip is not supported with `fetch_compressed` or `slice` options enabled.
2. `fetch_compressed` option in CDN resource settings overrides `gzipON` in rules. If you enable `fetch_compressed` in CDN resource and want to enable `gzipON` in rules, you need to specify `"fetch_compressed":false` for rules. (see [below for nested schema](#nestedatt--options--gzip_on))
- `host_header` (Attributes) Sets the Host header that CDN servers use when request content from an origin server.
Your server must be able to process requests with the chosen header.

If the option is `null`, the Host Header value is equal to first CNAME.

`hostHeader` and `forward_host_header` options cannot be enabled simultaneously. (see [below for nested schema](#nestedatt--options--host_header))
- `ignore_cookie` (Attributes) Defines whether the files with the Set-Cookies header are cached as one file or as different ones. (see [below for nested schema](#nestedatt--options--ignore_cookie))
- `ignore_query_string` (Attributes) How a file with different query strings is cached: either as one object (option is enabled) or as different objects (option is disabled.)

`ignoreQueryString`, `query_params_whitelist` and `query_params_blacklist` options cannot be enabled simultaneously. (see [below for nested schema](#nestedatt--options--ignore_query_string))
- `image_stack` (Attributes) Transforms JPG and PNG images (for example, resize or crop) and automatically converts them to WebP or AVIF format. (see [below for nested schema](#nestedatt--options--image_stack))
- `ip_address_acl` (Attributes) Controls access to the CDN resource content for specific IP addresses.

If you want to use IPs from our CDN servers IP list for IP ACL configuration, you have to independently monitor their relevance.

We recommend you use a script for automatically update IP ACL. [Read more.](/docs/api-reference/cdn/ip-addresses-list/get-cdn-servers-ip-addresses) (see [below for nested schema](#nestedatt--options--ip_address_acl))
- `limit_bandwidth` (Attributes) Allows to control the download speed per connection. (see [below for nested schema](#nestedatt--options--limit_bandwidth))
- `proxy_cache_key` (Attributes) Allows you to modify your cache key. If omitted, the default value is `$request_uri`.

Combine the specified variables to create a key for caching.
- **$`http_x_cdn_real_host`** — the original `Host` header sent by the client. Useful for splitting cache across multiple aliases served by a single CDN resource.
- **$`request_uri`** — the full original request URI including the query string (e.g., `/path?id=1`).
- **$scheme** — the request scheme, either `http` or `https`.
- **$uri** — the normalized request URI without the query string (e.g., `/path`).

**Warning**: Enabling and changing this option can invalidate your current cache and affect the cache hit ratio. Furthermore, the "Purge by pattern" option will not work. (see [below for nested schema](#nestedatt--options--proxy_cache_key))
- `proxy_cache_methods_set` (Attributes) Caching for POST requests along with default GET and HEAD. (see [below for nested schema](#nestedatt--options--proxy_cache_methods_set))
- `proxy_connect_timeout` (Attributes) The time limit for establishing a connection with the origin. (see [below for nested schema](#nestedatt--options--proxy_connect_timeout))
- `proxy_read_timeout` (Attributes) The time limit for receiving a partial response from the origin.
If no response is received within this time, the connection will be closed.

When the option is not set, the timeout is 30 seconds. (see [below for nested schema](#nestedatt--options--proxy_read_timeout))
- `query_params_blacklist` (Attributes) Files with the specified query parameters are cached as one object, files with other parameters are cached as different objects.

`ignoreQueryString`, `query_params_whitelist` and `query_params_blacklist` options cannot be enabled simultaneously. (see [below for nested schema](#nestedatt--options--query_params_blacklist))
- `query_params_whitelist` (Attributes) Files with the specified query parameters are cached as different objects, files with other parameters are cached as one object.

`ignoreQueryString`, `query_params_whitelist` and `query_params_blacklist` options cannot be enabled simultaneously. (see [below for nested schema](#nestedatt--options--query_params_whitelist))
- `query_string_forwarding` (Attributes) The Query String Forwarding feature allows for the seamless transfer of parameters embedded in playlist files to the corresponding media chunk files.
This functionality ensures that specific attributes, such as authentication tokens or tracking information, are consistently passed along from the playlist manifest to the individual media segments.
This is particularly useful for maintaining continuity in security, analytics, and any other parameter-based operations across the entire media delivery workflow. (see [below for nested schema](#nestedatt--options--query_string_forwarding))
- `redirect_http_to_https` (Attributes) Enables redirect from HTTP to HTTPS.

`redirect_http_to_https` and `redirect_https_to_http` options cannot be enabled simultaneously. (see [below for nested schema](#nestedatt--options--redirect_http_to_https))
- `redirect_https_to_http` (Attributes) Enables redirect from HTTPS to HTTP.

`redirect_http_to_https` and `redirect_https_to_http` options cannot be enabled simultaneously. (see [below for nested schema](#nestedatt--options--redirect_https_to_http))
- `referrer_acl` (Attributes) Controls access to the CDN resource content for specified domain names. (see [below for nested schema](#nestedatt--options--referrer_acl))
- `response_headers_hiding_policy` (Attributes) Hides HTTP headers from an origin server in the CDN response. (see [below for nested schema](#nestedatt--options--response_headers_hiding_policy))
- `rewrite` (Attributes) Changes and redirects requests from the CDN to the origin. It operates according to the [Nginx](https://nginx.org/en/docs/http/ngx_http_rewrite_module.html#rewrite) configuration. (see [below for nested schema](#nestedatt--options--rewrite))
- `secure_key` (Attributes) Configures access with tokenized URLs. This makes impossible to access content without a valid (unexpired) token. (see [below for nested schema](#nestedatt--options--secure_key))
- `slice` (Attributes) Requests and caches files larger than 10 MB in parts (no larger than 10 MB per part.) This reduces time to first byte.

The option is based on the [Slice](https://nginx.org/en/docs/http/ngx_http_slice_module.html) module.

Notes:

1. Origin must support HTTP Range requests.
2. Not supported with `gzipON`, `brotli_compression` or `fetch_compressed` options enabled. (see [below for nested schema](#nestedatt--options--slice))
- `sni` (Attributes) The hostname that is added to SNI requests from CDN servers to the origin server via HTTPS.

SNI is generally only required if your origin uses shared hosting or does not have a dedicated IP address.
If the origin server presents multiple certificates, SNI allows the origin server to know which certificate to use for the connection.

The option works only if `originProtocol` parameter is `HTTPS` or `MATCH`. (see [below for nested schema](#nestedatt--options--sni))
- `stale` (Attributes) Serves stale cached content in case of origin unavailability. (see [below for nested schema](#nestedatt--options--stale))
- `static_headers` (Attributes, Deprecated) **Legacy option**. Use the `static_response_headers` option instead.

Custom HTTP Headers that a CDN server adds to response. Up to fifty custom HTTP Headers can be specified. May contain a header with multiple values. (see [below for nested schema](#nestedatt--options--static_headers))
- `static_request_headers` (Attributes) Custom HTTP Headers for a CDN server to add to request. Up to fifty custom HTTP Headers can be specified. (see [below for nested schema](#nestedatt--options--static_request_headers))
- `static_response_headers` (Attributes) Custom HTTP Headers that a CDN server adds to a response. (see [below for nested schema](#nestedatt--options--static_response_headers))
- `user_agent_acl` (Attributes) Controls access to the content for specified User-Agents. (see [below for nested schema](#nestedatt--options--user_agent_acl))
- `waap` (Attributes) Allows to enable WAAP (Web Application and API Protection). (see [below for nested schema](#nestedatt--options--waap))
- `websockets` (Attributes) Enables or disables WebSockets connections to an origin server. (see [below for nested schema](#nestedatt--options--websockets))

<a id="nestedatt--options--allowed_http_methods"></a>
### Nested Schema for `options.allowed_http_methods`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Set of String)


<a id="nestedatt--options--brotli_compression"></a>
### Nested Schema for `options.brotli_compression`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Set of String) Allows to select the content types you want to compress.

`text/html` is a mandatory content type.


<a id="nestedatt--options--browser_cache_settings"></a>
### Nested Schema for `options.browser_cache_settings`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (String) Set the cache expiration time to '0s' to disable caching.

The maximum duration is any equivalent to `1y`.


<a id="nestedatt--options--cache_http_headers"></a>
### Nested Schema for `options.cache_http_headers`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (List of String)


<a id="nestedatt--options--cors"></a>
### Nested Schema for `options.cors`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Set of String) Value of the Access-Control-Allow-Origin header.

Possible values:
- **Adds * as the Access-Control-Allow-Origin header value** - Content will be uploaded for requests from any domain.
`"value": ["*"]`
- **Adds "$http_origin" as the Access-Control-Allow-Origin header value if the origin matches one of the listed domains** - Content will be uploaded only for requests from the domains specified in the field.
`"value": ["example.com", "example.org"]`
- **Adds "$http_origin" as the Access-Control-Allow-Origin header value** - Content will be uploaded for requests from any domain, and the domain from which the request was sent will be added to the "Access-Control-Allow-Origin" header in the response.
`"value": ["$http_origin"]`

Optional:

- `always` (Boolean) Defines whether the Access-Control-Allow-Origin header should be added to a response from CDN regardless of response code.

Possible values:
- **true** - Header will be added to a response regardless of response code.
- **false** - Header will only be added to responses with codes: 200, 201, 204, 206, 301, 302, 303, 304, 307, 308.


<a id="nestedatt--options--country_acl"></a>
### Nested Schema for `options.country_acl`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `excepted_values` (Set of String) List of countries according to ISO-3166-1.

The meaning of the parameter depends on `policy_type` value:
- **allow** - List of countries for which access is prohibited.
- **deny** - List of countries for which access is allowed.
- `policy_type` (String) Defines the type of CDN resource access policy.

Possible values:
- **allow** - Access is allowed for all the countries except for those specified in `excepted_values` field.
- **deny** - Access is denied for all the countries except for those specified in `excepted_values` field.
Available values: "allow", "deny".


<a id="nestedatt--options--disable_cache"></a>
### Nested Schema for `options.disable_cache`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - content caching is disabled.
- **false** - content caching is enabled.


<a id="nestedatt--options--disable_proxy_force_ranges"></a>
### Nested Schema for `options.disable_proxy_force_ranges`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--edge_cache_settings"></a>
### Nested Schema for `options.edge_cache_settings`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.

Optional:

- `custom_values` (Map of String) A MAP object representing the caching time for a response with a specific response code.

These settings have a higher priority than the `value` and `default` fields.
With `default`, they apply only if an origin server does not set a caching time with `Cache-Control` or `X-Accel-Expires` headers.

- Use `any` key to specify caching time for response codes not covered by `value`, `default`, or other `custom_values` keys.
- Use `0s` value to disable caching for a specific response code.
- `default` (String) Enables content caching according to the origin cache settings.

The value is applied to the following response codes 200, 201, 204, 206, 301, 302, 303, 304, 307, 308, if an origin server does not set a caching time with `Cache-Control` or `X-Accel-Expires` headers.

Responses with other codes are cached only if the origin sets a caching time for them with these headers, or their codes (or `any`) are specified in `custom_values`.

Use `0s` to cache only the codes specified in `custom_values` when the origin does not set a caching time.

The maximum duration is any equivalent to `1y`.
- `value` (String) Caching time.

The value is applied to the following response codes: 200, 206, 301, 302.
Responses with other codes will not be cached unless their codes (or `any`) are specified in `custom_values`.

Use `0s` to disable caching.

The maximum duration is any equivalent to `1y`.


<a id="nestedatt--options--fastedge"></a>
### Nested Schema for `options.fastedge`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.

Optional:

- `on_request_body` (Attributes) Allows to configure FastEdge application that will be called to handle request body as soon as CDN receives incoming HTTP request. (see [below for nested schema](#nestedatt--options--fastedge--on_request_body))
- `on_request_headers` (Attributes) Allows to configure FastEdge application that will be called to handle request headers as soon as CDN receives incoming HTTP request, **before cache**. (see [below for nested schema](#nestedatt--options--fastedge--on_request_headers))
- `on_request_headers_after_cache` (Attributes) Allows to configure FastEdge application that will be called to handle request headers as soon as CDN receives incoming HTTP request, **after cache**. (see [below for nested schema](#nestedatt--options--fastedge--on_request_headers_after_cache))
- `on_response_body` (Attributes) Allows to configure FastEdge application that will be called to handle response body before CDN sends the HTTP response. (see [below for nested schema](#nestedatt--options--fastedge--on_response_body))
- `on_response_headers` (Attributes) Allows to configure FastEdge application that will be called to handle response headers before CDN sends the HTTP response. (see [below for nested schema](#nestedatt--options--fastedge--on_response_headers))

<a id="nestedatt--options--fastedge--on_request_body"></a>
### Nested Schema for `options.fastedge.on_request_body`

Required:

- `app_id` (String) The ID of the application in FastEdge.

Optional:

- `enabled` (Boolean) Enables the FastEdge application on this stage.
- `execute_on_edge` (Boolean) Determines if the request should be executed at the edge nodes.
- `execute_on_shield` (Boolean) Determines if the request should be executed at the shield nodes.

At least one of `execute_on_edge` and `execute_on_shield` must be true.
- `interrupt_on_error` (Boolean) Determines if the request execution should be interrupted when an error occurs.


<a id="nestedatt--options--fastedge--on_request_headers"></a>
### Nested Schema for `options.fastedge.on_request_headers`

Required:

- `app_id` (String) The ID of the application in FastEdge.

Optional:

- `enabled` (Boolean) Enables the FastEdge application on this stage.
- `execute_on_edge` (Boolean) Determines if the request should be executed at the edge nodes.
- `execute_on_shield` (Boolean) Determines if the request should be executed at the shield nodes.

At least one of `execute_on_edge` and `execute_on_shield` must be true.
- `interrupt_on_error` (Boolean) Determines if the request execution should be interrupted when an error occurs.


<a id="nestedatt--options--fastedge--on_request_headers_after_cache"></a>
### Nested Schema for `options.fastedge.on_request_headers_after_cache`

Required:

- `app_id` (String) The ID of the application in FastEdge.

Optional:

- `enabled` (Boolean) Enables the FastEdge application on this stage.
- `execute_on_edge` (Boolean) Determines if the request should be executed at the edge nodes.
- `execute_on_shield` (Boolean) Determines if the request should be executed at the shield nodes.

At least one of `execute_on_edge` and `execute_on_shield` must be true.
- `interrupt_on_error` (Boolean) Determines if the request execution should be interrupted when an error occurs.


<a id="nestedatt--options--fastedge--on_response_body"></a>
### Nested Schema for `options.fastedge.on_response_body`

Required:

- `app_id` (String) The ID of the application in FastEdge.

Optional:

- `enabled` (Boolean) Enables the FastEdge application on this stage.
- `execute_on_edge` (Boolean) Determines if the request should be executed at the edge nodes.
- `execute_on_shield` (Boolean) Determines if the request should be executed at the shield nodes.

At least one of `execute_on_edge` and `execute_on_shield` must be true.
- `interrupt_on_error` (Boolean) Determines if the request execution should be interrupted when an error occurs.


<a id="nestedatt--options--fastedge--on_response_headers"></a>
### Nested Schema for `options.fastedge.on_response_headers`

Required:

- `app_id` (String) The ID of the application in FastEdge.

Optional:

- `enabled` (Boolean) Enables the FastEdge application on this stage.
- `execute_on_edge` (Boolean) Determines if the request should be executed at the edge nodes.
- `execute_on_shield` (Boolean) Determines if the request should be executed at the shield nodes.

At least one of `execute_on_edge` and `execute_on_shield` must be true.
- `interrupt_on_error` (Boolean) Determines if the request execution should be interrupted when an error occurs.



<a id="nestedatt--options--fetch_compressed"></a>
### Nested Schema for `options.fetch_compressed`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--follow_origin_redirect"></a>
### Nested Schema for `options.follow_origin_redirect`

Required:

- `codes` (Set of Number) Redirect status code that the origin server returns.

To serve up to date content to end users, you will need to purge the cache after managing the option.
- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--force_return"></a>
### Nested Schema for `options.force_return`

Required:

- `body` (String) URL for redirection or text.
- `code` (Number) Status code value.
- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.

Optional:

- `time_interval` (Attributes) Controls the time at which a custom HTTP response code should be applied. By default, a custom HTTP response code is applied at any time. (see [below for nested schema](#nestedatt--options--force_return--time_interval))

<a id="nestedatt--options--force_return--time_interval"></a>
### Nested Schema for `options.force_return.time_interval`

Required:

- `end_time` (String) Time until which a custom HTTP response code should be applied. Indicated in 24-hour format.
- `start_time` (String) Time from which a custom HTTP response code should be applied. Indicated in 24-hour format.

Optional:

- `time_zone` (String) Time zone used to calculate time.



<a id="nestedatt--options--forward_host_header"></a>
### Nested Schema for `options.forward_host_header`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--gzip_on"></a>
### Nested Schema for `options.gzip_on`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--host_header"></a>
### Nested Schema for `options.host_header`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (String) Host Header value.


<a id="nestedatt--options--ignore_cookie"></a>
### Nested Schema for `options.ignore_cookie`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled, files with cookies are cached as one file.
- **false** - Option is disabled, files with cookies are cached as different files.


<a id="nestedatt--options--ignore_query_string"></a>
### Nested Schema for `options.ignore_query_string`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--image_stack"></a>
### Nested Schema for `options.image_stack`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.

Optional:

- `avif_enabled` (Boolean) Enables or disables automatic conversion of JPEG and PNG images to AVI format.
- `png_lossless` (Boolean) Enables or disables compression without quality loss for PNG format.
- `quality` (Number) Defines quality settings for JPG and PNG images. The higher the value, the better the image quality, and the larger the file size after conversion.
- `webp_enabled` (Boolean) Enables or disables automatic conversion of JPEG and PNG images to WebP format.


<a id="nestedatt--options--ip_address_acl"></a>
### Nested Schema for `options.ip_address_acl`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `excepted_values` (Set of String) List of IP addresses with a subnet mask.

The meaning of the parameter depends on `policy_type` value:
- **allow** - List of IP addresses for which access is prohibited.
- **deny** - List of IP addresses for which access is allowed.

Examples:
- `192.0.2.10/32`
- `2001:db8::8/128`
- `policy_type` (String) IP access policy type.

Possible values:
- **allow** - Allow access to all IPs except IPs specified in "excepted_values" field.
- **deny** - Deny access to all IPs except IPs specified in "excepted_values" field.
Available values: "allow", "deny".


<a id="nestedatt--options--limit_bandwidth"></a>
### Nested Schema for `options.limit_bandwidth`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `limit_type` (String) Method of controlling the download speed per connection.

Possible values:
- **static** - Use speed and buffer fields to set the download speed limit.
- **dynamic** - Use query strings **speed** and **buffer** to set the download speed limit.

For example, when requesting content at the link

```
http://cdn.example.com/video.mp4?speed=50k&buffer=500k
```

the download speed will be limited to 50kB/s after 500 kB.
Available values: "static", "dynamic".

Optional:

- `buffer` (Number) Amount of downloaded data after which the user will be rate limited.
- `speed` (Number) Maximum download speed per connection.


<a id="nestedatt--options--proxy_cache_key"></a>
### Nested Schema for `options.proxy_cache_key`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (String) Key for caching.


<a id="nestedatt--options--proxy_cache_methods_set"></a>
### Nested Schema for `options.proxy_cache_methods_set`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--proxy_connect_timeout"></a>
### Nested Schema for `options.proxy_connect_timeout`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (String) Timeout value in seconds.

Supported range: **1s - 5s**.


<a id="nestedatt--options--proxy_read_timeout"></a>
### Nested Schema for `options.proxy_read_timeout`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (String) Timeout value in seconds.

Supported range: **1s - 120s**.


<a id="nestedatt--options--query_params_blacklist"></a>
### Nested Schema for `options.query_params_blacklist`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Set of String) List of query parameters.


<a id="nestedatt--options--query_params_whitelist"></a>
### Nested Schema for `options.query_params_whitelist`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Set of String) List of query parameters.


<a id="nestedatt--options--query_string_forwarding"></a>
### Nested Schema for `options.query_string_forwarding`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `forward_from_file_types` (Set of String) The `forward_from_files_types` field specifies the types of playlist files from which parameters will be extracted and forwarded.
This typically includes formats that list multiple media chunk references, such as HLS and DASH playlists.
Parameters associated with these playlist files (like query strings or headers) will be propagated to the chunks they reference.
- `forward_to_file_types` (Set of String) The field specifies the types of media chunk files to which parameters, extracted from playlist files, will be forwarded.
These refer to the actual segments of media content that are delivered to viewers.
Ensuring the correct parameters are forwarded to these files is crucial for maintaining the integrity of the streaming session.

Optional:

- `forward_except_keys` (Set of String) The `forward_except_keys` field provides a mechanism to exclude specific parameters from being forwarded from playlist files to media chunk files.
By listing certain keys in this field, you can ensure that these parameters are omitted during the forwarding process.
This is particularly useful for preventing sensitive or irrelevant information from being included in requests for media chunks, thereby enhancing security and optimizing performance.
- `forward_only_keys` (Set of String) The `forward_only_keys` field allows for granular control over which specific parameters are forwarded from playlist files to media chunk files.
By specifying certain keys, only those parameters will be propagated, ensuring that only relevant information is passed along.
This is particularly useful for security and performance optimization, as it prevents unnecessary or sensitive data from being included in requests for media chunks.


<a id="nestedatt--options--redirect_http_to_https"></a>
### Nested Schema for `options.redirect_http_to_https`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--redirect_https_to_http"></a>
### Nested Schema for `options.redirect_https_to_http`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--referrer_acl"></a>
### Nested Schema for `options.referrer_acl`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `excepted_values` (Set of String) List of domain names or wildcard domains (without protocol: `http://` or `https://`.)

The meaning of the parameter depends on `policy_type` value:
- **allow** - List of domain names for which access is prohibited.
- **deny** - List of IP domain names for which access is allowed.

Examples:
- `example.com`
- `*.example.com`
- `policy_type` (String) Policy type.

Possible values:
- **allow** - Allow access to all domain names except the domain names specified in `excepted_values` field.
- **deny** - Deny access to all domain names except the domain names specified in `excepted_values` field.
Available values: "allow", "deny".


<a id="nestedatt--options--response_headers_hiding_policy"></a>
### Nested Schema for `options.response_headers_hiding_policy`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `mode` (String) How HTTP headers are hidden from the response.

Possible values:
- **show** - Hide only HTTP headers listed in the `excepted` field.
- **hide** - Hide all HTTP headers except headers listed in the "excepted" field.
Available values: "hide", "show".

Optional:

- `excepted` (Set of String) List of HTTP headers. Required when `response_headers_hiding_policy` is set. The names are not case-sensitive.

Parameter meaning depends on the value of the `mode` field:
- **show** - List of HTTP headers to hide from response.
- **hide** - List of HTTP headers to include in response. Other HTTP headers will be hidden.

The following headers are required and cannot be hidden from response:
- `Connection`
- `Content-Length`
- `Content-Type`
- `Date`
- `Server`


<a id="nestedatt--options--rewrite"></a>
### Nested Schema for `options.rewrite`

Required:

- `body` (String) Path for the Rewrite option.

Example:
- `/(.*) /media/$1`
- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.

Optional:

- `flag` (String) Flag for the Rewrite option.

Possible values:
- **last** - Stop processing the current set of `ngx_http_rewrite_module` directives and start a search for a new location matching changed URI.
- **break** - Stop processing the current set of the Rewrite option.
- **redirect** - Return a temporary redirect with the 302 code; used when a replacement string does not start with `http://`, `https://`, or `$scheme`.
- **permanent** - Return a permanent redirect with the 301 code.
Available values: "break", "last", "redirect", "permanent".


<a id="nestedatt--options--secure_key"></a>
### Nested Schema for `options.secure_key`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `key` (String) Key generated on your side that will be used for URL signing.

Optional:

- `type` (Number) Type of URL signing.

Possible types:
- **Type 0** - Includes end user IP to secure token generation.
- **Type 2** - Excludes end user IP from secure token generation.
Available values: 0, 2.


<a id="nestedatt--options--slice"></a>
### Nested Schema for `options.slice`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--sni"></a>
### Nested Schema for `options.sni`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.

Optional:

- `custom_hostname` (String) Custom SNI hostname.

It is required if `sni_type` is set to custom.
- `sni_type` (String) SNI (Server Name Indication) type.

Possible values:
- **dynamic** - SNI hostname depends on `hostHeader` and `forward_host_header` options.
It has several possible combinations:
  - If the `hostHeader` option is enabled and specified, SNI hostname matches the Host header.
  - If the `forward_host_header` option is enabled and has true value, SNI hostname matches the Host header used in the request made to a CDN.
  - If the `hostHeader` and `forward_host_header` options are disabled, SNI hostname matches the primary CNAME.
- **custom** - custom SNI hostname is in use.
Available values: "dynamic", "custom".


<a id="nestedatt--options--stale"></a>
### Nested Schema for `options.stale`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Set of String) Defines list of errors for which "Always online" option is applied.


<a id="nestedatt--options--static_headers"></a>
### Nested Schema for `options.static_headers`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (String) A MAP for static headers in a format of `header_name: header_value`.

Restrictions:
- **Header name** - Maximum 128 symbols, may contain Latin letters (A-Z, a-z), numbers (0-9), dashes, and underscores.
- **Header value** - Maximum 512 symbols, may contain letters (a-z), numbers (0-9), spaces, and symbols (`~!@#%%^&*()-_=+ /|\";:?.,><{}[]). Must start with a letter, number, asterisk or {.


<a id="nestedatt--options--static_request_headers"></a>
### Nested Schema for `options.static_request_headers`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Map of String) A MAP for static headers in a format of `header_name: header_value`.

Restrictions:
- **Header name** - Maximum 255 symbols, may contain Latin letters (A-Z, a-z), numbers (0-9), dashes, and underscores.
- **Header value** - Maximum 512 symbols, may contain letters (a-z), numbers (0-9), spaces, and symbols (`~!@#%%^&*()-_=+ /|\";:?.,><{}[]). Must start with a letter, number, asterisk or {.


<a id="nestedatt--options--static_response_headers"></a>
### Nested Schema for `options.static_response_headers`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Attributes List) (see [below for nested schema](#nestedatt--options--static_response_headers--value))

<a id="nestedatt--options--static_response_headers--value"></a>
### Nested Schema for `options.static_response_headers.value`

Required:

- `name` (String) HTTP Header name.

Restrictions:
- Maximum 128 symbols.
- Latin letters (A-Z, a-z,) numbers (0-9,) dashes, and underscores only.
- `value` (List of String) Header value.

Restrictions:
- Maximum 512 symbols.
- Letters (a-z), numbers (0-9), spaces, and symbols (`~!@#%%^&*()-_=+ /|\";:?.,><{}[]).
- Must start with a letter, number, asterisk or {.
- Multiple values can be added.

Optional:

- `always` (Boolean) Defines whether the header will be added to a response from CDN regardless of response code.

Possible values:
- **true** - Header will be added to a response from CDN regardless of response code.
- **false** - Header will be added only to the following response codes: 200, 201, 204, 206, 301, 302, 303, 304, 307, 308.



<a id="nestedatt--options--user_agent_acl"></a>
### Nested Schema for `options.user_agent_acl`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `excepted_values` (Set of String) List of User-Agents that will be allowed/denied.

The meaning of the parameter depends on `policy_type`:
- **allow** - List of User-Agents for which access is prohibited.
- **deny** - List of User-Agents for which access is allowed.

You can provide exact User-Agent strings or regular expressions. Regular expressions must start
with `~` (case-sensitive) or `~*` (case-insensitive).

Use an empty string `""` to allow/deny access when the User-Agent header is empty.
- `policy_type` (String) User-Agents policy type.

Possible values:
- **allow** - Allow access for all User-Agents except specified in `excepted_values` field.
- **deny** - Deny access for all User-Agents except specified in `excepted_values` field.
Available values: "allow", "deny".


<a id="nestedatt--options--waap"></a>
### Nested Schema for `options.waap`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


<a id="nestedatt--options--websockets"></a>
### Nested Schema for `options.websockets`

Required:

- `enabled` (Boolean) Controls the option state.

Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.
- `value` (Boolean) Possible values:
- **true** - Option is enabled.
- **false** - Option is disabled.


## Import

Import is supported using the following syntax:

```shell
$ terraform import gcore_cdn_rule_template.example '<rule_template_id>'
```

