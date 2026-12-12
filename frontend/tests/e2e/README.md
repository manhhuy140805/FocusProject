# E2E testing

## Email confirmation

Like the Dex login test, email confirmation needs external services. CI starts
Mailpit and a separate mail-enabled API before Playwright. Tests connect through
`MAILER_API_URL` (default `http://127.0.0.1:3457/api/v1`) and `MAILPIT_URL`
(default `http://127.0.0.1:8025`). The main test API keeps mail disabled.

For local runs, start Mailpit in one terminal:

```shell
docker run --rm --name vikunja-e2e-mailpit \
  -p 127.0.0.1:1025:1025 -p 127.0.0.1:8025:8025 axllent/mailpit:v1.31.1
```

From the repository root, start the mail-enabled API in another terminal:

```shell
mage build
mail_test_root=$(mktemp -d)
mkdir -p "$mail_test_root/files"
VIKUNJA_SERVICE_INTERFACE=127.0.0.1:3457 \
VIKUNJA_SERVICE_PUBLICURL=http://127.0.0.1:4173/ \
VIKUNJA_SERVICE_ROOTPATH="$mail_test_root" \
VIKUNJA_FILES_BASEPATH="$mail_test_root/files" \
VIKUNJA_DATABASE_TYPE=sqlite VIKUNJA_DATABASE_PATH=memory \
VIKUNJA_AUTH_OPENID_ENABLED=0 VIKUNJA_REDIS_ENABLED=0 \
VIKUNJA_MAILER_ENABLED=1 VIKUNJA_MAILER_HOST=127.0.0.1 \
VIKUNJA_MAILER_PORT=1025 VIKUNJA_MAILER_FORCESSL=0 \
./vikunja web
rm -rf "$mail_test_root"
```

Then run the tests from the repository root, fixing the frontend port so the
confirmation links point to the test frontend:

```shell
VIKUNJA_E2E_FRONTEND_PORT=4173 mage test:e2e 'tests/e2e/user/registration.spec.ts'
```

Stop Mailpit and the mail-enabled API when finished.

## OpenID login (Dex)

The `openid-login.spec.ts` test needs the Dex testing container. CI runs it as
a service on `dex:5556`, but the image's issuer is `http://dex:5556`, which
needs an `/etc/hosts` entry. Locally, override the issuer to `127.0.0.1`
instead (download the config, patch it, mount it):

```shell
docker run --rm --name vikunja-e2e-dex -d \
  -p 127.0.0.1:5556:5556 \
  ghcr.io/go-vikunja/dex-testing:main
docker exec vikunja-e2e-dex cat /etc/dex/config.docker.yaml \
  | sed 's|issuer: http://dex:5556|issuer: http://127.0.0.1:5556|' > /tmp/dex-config.yaml
docker rm -f vikunja-e2e-dex
docker run --rm --name vikunja-e2e-dex -d \
  -p 127.0.0.1:5556:5556 \
  -v /tmp/dex-config.yaml:/etc/dex/config.docker.yaml:ro \
  ghcr.io/go-vikunja/dex-testing:main
```

Then run the spec with the frontend port pinned (Dex only allows port 4173
redirect URIs):

```shell
VIKUNJA_E2E_FRONTEND_PORT=4173 \
VIKUNJA_AUTH_OPENID_ENABLED=1 \
VIKUNJA_AUTH_OPENID_PROVIDERS_DEX_NAME=Dex \
VIKUNJA_AUTH_OPENID_PROVIDERS_DEX_AUTHURL=http://127.0.0.1:5556 \
VIKUNJA_AUTH_OPENID_PROVIDERS_DEX_CLIENTID=vikunja \
VIKUNJA_AUTH_OPENID_PROVIDERS_DEX_CLIENTSECRET=secret \
mage test:e2e 'tests/e2e/user/openid-login.spec.ts'
```
