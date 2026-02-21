# Vendored frontend assets

Settings UI embeds React UMD production bundles for runtime portability (no npm required at runtime).

Current versions:
- `react.production.min.js`: React 18.3.1
- `react-dom.production.min.js`: ReactDOM 18.3.1

Source URLs:
- https://unpkg.com/react@18.3.1/umd/react.production.min.js
- https://unpkg.com/react-dom@18.3.1/umd/react-dom.production.min.js

Refresh command:

```bash
curl -fsSL https://unpkg.com/react@18.3.1/umd/react.production.min.js -o internal/settingsui/web/static/vendor/react.production.min.js
curl -fsSL https://unpkg.com/react-dom@18.3.1/umd/react-dom.production.min.js -o internal/settingsui/web/static/vendor/react-dom.production.min.js
```
