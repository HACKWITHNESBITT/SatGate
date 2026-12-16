# API Contract

## Canonical resources

The Go backend in `services/api` is the canonical API surface. The frontend talks to it exclusively through the paths below. The legacy Rust service (`services/api/src`) used `sites`/`submissions`; those names are retained only as frontend aliases (`getSite`, `getSubmissions`) and are not part of the canonical contract.

| Resource | Path                           | Auth           | Notes                                                           |
| -------- | ------------------------------ | -------------- | --------------------------------------------------------------- |
| Forms    | `GET /api/forms`               | Bearer JWT     | Owner scoped                                                    |
| Form     | `GET /api/forms/:id`           | Bearer JWT     | 404 for other owners                                            |
| Forms    | `POST /api/forms`              | Bearer JWT     | `name`, `domain`, `amount_sats` (1–10000)                       |
| Form     | `PUT /api/forms/:id`           | Bearer JWT     | Owner scoped                                                    |
| Form     | `DELETE /api/forms/:id`        | Bearer JWT     | Cascades messages/invoices/events                               |
| Messages | `GET /api/messages`            | Bearer JWT     | Paid messages for the authenticated owner                       |
| Invoice  | `POST /api/invoices`           | Public         | `form_id`, `sender_name`, `sender_email`, `body` (min 10 chars) |
| Invoice  | `GET /api/invoices/:id`        | Public         | `status`, `paid_at`; 404 when missing                           |
| Webhook  | `POST /api/webhooks/lightning` | HMAC signature | `X-SatGate-Signature`                                           |

`POST /api/invoices` returns both `payment_request` and `payment_hash`. The frontend polls `GET /api/invoices/:payment_hash` and treats `status === "paid"` as settled.

## Terminology

- **Form** replaces the older _site_.
- **Message** replaces the older _submission_.

`apps/web/lib/api.ts` exposes the canonical names (`getForm`, `getMessages`, etc.) and keeps thin aliases for callers that still use the legacy names.

## Deferred surfaces

`POST /api/withdraw` is not implemented by the Go backend yet and remains on the legacy backend until the withdrawal milestone.
