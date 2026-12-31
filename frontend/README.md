# Taskify web client

Start the API on port 8080 as described in the [backend guide](../backend/README.md). From this folder run `npm ci` and `npm start` with Node 22. Open [localhost:3000](http://localhost:3000). The development server proxies API requests to the local Go server. Swagger is at [localhost:8080/swagger/index.html](http://localhost:8080/swagger/index.html).

Production builds use `npm run build` and the included Nginx configuration. The default API path is `/api/v1`. For a separate API origin, set `REACT_APP_API_URL` including the full API prefix before building and allow the UI origin on the server. Do not put credentials into client build variables.

Run `CI=true npm test -- --watchAll=false --runInBand` for React and client session tests. The [project guide](../README.md#swagger-and-automated-tests) describes Playwright and the complete Compose workflow.
