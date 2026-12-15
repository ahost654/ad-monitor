# PHP Integration

Drop `atm-monitor.php` alongside your website entry point and call `atm_monitor()` before any HTML output:

```php
<?php
require __DIR__ . '/atm-monitor.php';
atm_monitor(getenv('ATM_API_BASE') ?: 'https://your-platform.example.com', 'ck_...', 'cs_...');
```

## Behavior

- Sends an HMAC-SHA256 signed request to `/api/v1/integrations/events`.
- Redirects all eligible visitors uniformly to the configured destination (`302 Found`).
- Fails open without errors if the campaign is paused, the subscription expires, the API is unreachable, or the request times out (`2.0s` default timeout).
- Does not inspect or alter routing based on advertising reviewer or crawler user agents.
