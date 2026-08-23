# Bug Reproduction

## Observed behavior

Looking up an asset that does not exist returns an error body containing
`resource not found`, but the HTTP response status is `500 Internal Server Error`.
This makes a missing device appear as a service failure to monitoring.

## How to trigger

Send a request through the asset handler for an asset ID that is not present in
the in-memory repository. The repository returns `domain.ErrNotFound`, but the
handler and response helper format that error before status mapping.

## Actual error chain behavior

The reproduction showed that the repository error initially matches
`domain.ErrNotFound`. After the handler formats it, the text becomes
`load asset: resource not found`; after the response helper formats it again,
the error is rendered as `request failed: load asset: resource not found` and
the response is assigned HTTP 500.
