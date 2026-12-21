# Instagram photo delivery

## Purpose

Grant temporary read access to a single team JPEG for Instagram publication.

## Ownership

`media.go` owns eligibility, grant creation and the GET/HEAD handler. The API registers the route and the scheduler issues grants.

## Local Contracts

- Require an explicit HTTPS origin and a private key. Never log or persist the grant URL.
- Bind authenticated ciphertext to team ID, media ID, digest and ten-minute expiry. Verify the grant before lookup. Invalid or missing grants return 404.
- Verify stored file size, JPEG header and dimensions. Exclude remote IDs and provider mappings. Keep team preview authentication unchanged.

## Verification

Run `go test ./internal/instagrammedia ./api ./internal/scheduler`.

## Child DOX Index

None.
