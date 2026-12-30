# oauth exchange

The `exchange` command exchanges an authorization code for tokens and builds a
principal from the userinfo endpoint, applying the provider's field map. These
tests stand up a tiny local Go mock OAuth server (token + userinfo endpoints)
in a `beforeAll` hook and assert that the principal is built correctly and that
the field map is applied (a GitHub-style `id` → `sub` remap). Error paths for
missing resolved URLs are tested without a server.

## token exchange against a mock server

The mock OAuth server (`mock.go`, shipped alongside this test) is
started in `beforeAll` and stopped in `afterAll`. It serves a token endpoint and
a GitHub-style userinfo endpoint on `localhost:8731`.

```beforeAll
go build -o ./mock-8731 mock.go || exit 1
nohup ./mock-8731 8731 >/dev/null 2>&1 &
echo $! > mock-8731.pid
sleep 1
```

```afterAll
kill "$(cat mock-8731.pid)"
rm -f mock-8731.pid mock-8731
```

### should exchange the code and build a principal applying the field map (id to sub)

```execute
aux4 oauth exchange --provider github --tokenUrl http://localhost:8731/token --userinfoUrl http://localhost:8731/userinfo --clientId CID --clientSecret CSECRET --code authcode123 --codeVerifier verifier456 --redirectUri https://app.example/callback --map '{"id":"sub","login":"username"}'
```

```expect:json
{
  "email": "octo@example.com",
  "name": "The Octocat",
  "provider": "github",
  "sub": 4242,
  "username": "octocat"
}
```

### should pass profile fields through unchanged when no map is given

```execute
aux4 oauth exchange --provider plain --tokenUrl http://localhost:8731/token --userinfoUrl http://localhost:8731/userinfo --clientId CID --clientSecret CSECRET --code authcode123 --codeVerifier verifier456 --redirectUri https://app.example/callback
```

```expect:json
{
  "email": "octo@example.com",
  "id": 4242,
  "login": "octocat",
  "name": "The Octocat",
  "provider": "plain"
}
```

### should also return the tokens when includeTokens is true

```execute
aux4 oauth exchange --provider github --tokenUrl http://localhost:8731/token --userinfoUrl http://localhost:8731/userinfo --clientId CID --clientSecret CSECRET --code authcode123 --codeVerifier verifier456 --redirectUri https://app.example/callback --map '{"id":"sub"}' --includeTokens true
```

```expect:json
{
  "accessToken": "mockaccess",
  "refreshToken": "mockrefresh",
  "idToken": "mockid",
  "expiresIn": 3600,
  "tokenType": "bearer",
  "principal": {
    "email": "octo@example.com",
    "login": "octocat",
    "name": "The Octocat",
    "provider": "github",
    "sub": 4242
  }
}
```

### should authenticate with HTTP Basic when clientSecretIn is basic

The `/token-basic` endpoint accepts credentials only in the `Authorization: Basic`
header and rejects a `client_secret` in the body (as X's confidential clients do).

```execute
aux4 oauth exchange --provider x --tokenUrl http://localhost:8731/token-basic --userinfoUrl http://localhost:8731/userinfo --clientId CID --clientSecret CSECRET --code authcode123 --codeVerifier verifier456 --redirectUri https://app.example/callback --clientSecretIn basic --includeTokens true
```

```expect:partial
"accessToken":"mockaccess-basic"
```

### should fail against a Basic-only endpoint when the secret is sent in the body

```execute
aux4 oauth exchange --provider x --tokenUrl http://localhost:8731/token-basic --userinfoUrl http://localhost:8731/userinfo --clientId CID --clientSecret CSECRET --code authcode123 --codeVerifier verifier456 --redirectUri https://app.example/callback
```

```error:partial
Error: token endpoint returned 401
```

### should resolve the tokenUrl, userinfoUrl, and field map from the user config

```file:config.yaml
config:
  github:
    tokenUrl: http://localhost:8731/token
    userinfoUrl: http://localhost:8731/userinfo
    map:
      id: sub
      login: username
```

```execute
aux4 oauth exchange --provider github --configFile config.yaml --clientId CID --clientSecret CSECRET --code authcode123 --codeVerifier verifier456 --redirectUri https://app.example/callback
```

```expect:json
{
  "email": "octo@example.com",
  "name": "The Octocat",
  "provider": "github",
  "sub": 4242,
  "username": "octocat"
}
```

### should fail when the token endpoint rejects the code

```execute
aux4 oauth exchange --provider github --tokenUrl http://localhost:8731/token --userinfoUrl http://localhost:8731/userinfo --clientId CID --clientSecret CSECRET --code wrongcode --codeVerifier verifier456 --redirectUri https://app.example/callback
```

```error:partial
Error: token endpoint returned 400*?
```

## missing-URL error paths

### should fail for an unknown provider with no tokenUrl

```execute
aux4 oauth exchange --provider notaprovider --clientId X --code C --codeVerifier V --redirectUri https://app.example/callback
```

```error:partial
Error: no tokenUrl for provider 'notaprovider'; pass --tokenUrl or install a provider package
```

### should fail when tokenUrl resolves but userinfoUrl is missing

```execute
aux4 oauth exchange --provider acme --tokenUrl https://acme.example/token --clientId X --code C --codeVerifier V --redirectUri https://app.example/callback
```

```error:partial
Error: no userinfoUrl for provider 'acme'; pass --userinfoUrl or install a provider package
```
