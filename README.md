# CleanTrack messaging contracts

This module models direct text messages. It contains no HTTP server or provider clients.

## Packages

- `dto` defines CleanTrack, WAHA and Green API JSON payloads, including webhooks.
- `domain` tracks one notification across provider attempts and receipt events.
  ProviderAccount identifies the WAHA session or Green API instance.
- `mapping` converts a validated CleanTrack request to a notification and
  builds the outbound requests. Run `go test ./...` from the module root.

## Proposed CleanTrack request

Send JSON to `POST /api/v1/messages` with a gateway-specific `X-Api-Key`.
CleanTrack's `notifyOrder` knows the order ID and event. Its current
`sendText(recipient, text)` interface must also pass the notification context.

```json
{
  "notificationId": "15e981ad-a451-4b04-bc10-0c59599360a9",
  "orderId": 1842,
  "event": "order-ready",
  "recipient": "221770000000",
  "text": "Votre commande CT-1842 est prête."
}
```

Generate and persist one notification ID per intended send in CleanTrack.
Reuse it on retries and across provider attempts. Enforce uniqueness in
Postgres before dispatch. Return the existing result on an identical retry
and reject changed content under the same ID with HTTP 409.
Validate a positive order ID, event (order-created or order-ready), nonblank
text and international digits matching ^[1-9][0-9]{8,14}$ before mapping.

Example response after a provider accepts the message

```json
{"notificationId":"15e981ad-a451-4b04-bc10-0c59599360a9","status":"queued","messageId":"provider-id"}
```

## Provider authentication and requests

The gateway should authenticate each outbound request with its own provider
credentials. Keep the key CleanTrack sends to the gateway separate, even
though both CleanTrack and WAHA use the same header name. Never forward
incoming credentials to a provider.

The examples use CleanTrack's existing environment variable names. The Go
clients will need to read these values on the server. Replace each placeholder
at runtime and keep secrets out of source control, logs and traces.

### WAHA

| Gateway variable | Where to get the value |
| --- | --- |
| `WAHA_BASE_URL` | WAHA server base URL, without `/api/sendText` |
| `WAHA_API_KEY` | Raw API key from the WAHA deployment's private `.env` |
| `WAHA_SESSION` | Linked session name, usually `default` |

Send the raw key in `X-Api-Key` without a `Bearer` prefix. The session selects
the sender. Dashboard and Swagger passwords are only for their web interfaces.

```http
POST {WAHA_BASE_URL}/api/sendText
Content-Type: application/json
X-Api-Key: {WAHA_API_KEY}

{"session":"default","chatId":"221770000000@c.us","text":"Votre commande CT-1842 est prête."}
```

Read `id` from the JSON response. See [WAHA API key authentication](https://waha.devlike.pro/docs/how-to/security/).

### Green API

Copy all three values from the same instance in the Green API console.

| Gateway variable | Green API console field |
| --- | --- |
| `GREEN_API_URL` | `apiUrl` (HTTPS base URL) |
| `GREEN_API_INSTANCE_ID` | `idInstance` |
| `GREEN_API_TOKEN` | `apiTokenInstance` |

The instance token goes in the final URL path segment. This request needs no
`Authorization` or `X-Api-Key` header. Escape the instance ID and token as
individual path segments. Redact the URL from logs and raw transport errors.

```http
POST {GREEN_API_URL}/waInstance{GREEN_API_INSTANCE_ID}/sendMessage/{GREEN_API_TOKEN}
Content-Type: application/json

{"chatId":"221770000000@c.us","message":"Votre commande CT-1842 est prête."}
```

Read `idMessage` from the JSON response. See [Green API SendMessage](https://green-api.com/en/docs/api/sending/SendMessage/).

## Tracking

Record each attempt separately under notificationId. A successful HTTP response
with a nonempty provider ID means queued. A timeout or missing ID leaves the
outcome unknown. Avoid automatic resends in that case. Only fall back on
confirmed pre-send rejections, such as a WAHA session-state 422 with the
expected session, a failed status and WORKING in expected.

Deduplicate WAHA callbacks by envelope id. Match outgoing message.ack payload.id
to provider, session and provider message ID. Keep unmatched receipts for
later reconciliation. Session.status events describe the session as a whole.
Green API delivery receipts require a separate webhook contract.
