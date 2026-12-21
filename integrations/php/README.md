# PHP Integration (Adflux)

Drop `atm-monitor.php` alongside your website entry point and call `atm_monitor()` before any HTML output:

```php
<?php
require __DIR__ . '/atm-monitor.php';
atm_monitor(getenv('ATM_API_BASE') ?: 'https://your-platform.example.com', 'ck_...', 'cs_...');
```

## Behavior

- Sends an HMAC-SHA256 signed request to `/api/v1/integrations/events` including the verified `visitor_ip` (resolved right-to-left only when `REMOTE_ADDR` is a trusted reverse proxy), canonical request path, and proxy indicator headers.
- Enforces default global bot protection (HTTP `403` for automated bots while exempting genuine Google and Facebook crawlers verified by IP ownership in the backend) and all configured security policies uniformly.
- When global bot protection, an active security rule, IP blocklist, or rate limit denies access, returns HTTP `403 Forbidden` with an explicit Access Denied page displaying the denial reason, matched security rule, Incident Reference ID, and a link to submit a false-positive support ticket.
- Otherwise redirects all permitted visitors uniformly (`302 Found`) with identical destination behavior and zero advertising-review evasion or crawler-specific content concealment.
- Fails open without errors if the campaign is paused, the subscription expires, the API is unreachable, or the request times out (`2.0s` default timeout).

## Consistent Enforcement on Protected Subdirectories

To guarantee direct requests to files inside protected subdirectories (such as `/protected/panel.php` or `/members/download.php`) cannot bypass security rules:

1. Create a small prepend bootstrap file (e.g. `atm-prepend.php`) outside the webroot or protected directory:
   ```php
   <?php
   require_once __DIR__ . '/atm-monitor.php';
   atm_monitor(getenv('ATM_API_BASE') ?: 'https://your-platform.example.com', 'ck_...', 'cs_...');
   ```
2. Enforce it across the protected directory or entire virtual host:
   - **Apache (`.htaccess` inside `/protected/` or vhost)**:
     ```apache
     php_value auto_prepend_file "/var/www/site/atm-prepend.php"
     ```
   - **Nginx + PHP-FPM**:
     ```nginx
     location ~ ^/protected/.*\.php$ {
         include fastcgi_params;
         fastcgi_param PHP_VALUE "auto_prepend_file=/var/www/site/atm-prepend.php";
         fastcgi_pass unix:/run/php/php8.4-fpm.sock;
     }
     ```
   For non-PHP static assets in a protected directory, route requests through a PHP front controller or mirror IP/proxy rules in Nginx `location /protected/`.
