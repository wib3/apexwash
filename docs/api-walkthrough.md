# ApexWash API walkthrough

A reproducible request/response flow for reviewers. It takes about a minute and
exercises the live deployment end to end: anonymous rejection, account
creation, an authenticated booking, and the JSON API.

Use a **throwaway email address** — signup creates a real customer account on
the demo instance.

The API contract lives in [`openapi.yaml`](../openapi.yaml).

## 1. Confirm that anonymous requests are rejected

```sh
curl -i https://apexwash.onrender.com/api/orders
```

```http
HTTP/2 401
content-type: text/plain; charset=utf-8

Unauthorized: Login required to access API
```

The live app is on Render's free tier; the first request after idle can take
20–30 seconds.

## 2. Create a customer account

The cookie jar (`-c cookies.txt`) stores the signed `customer_session` cookie
returned by the redirect.

```sh
curl -s -o /dev/null -w '%{http_code}\n' \
  -c cookies.txt \
  -X POST https://apexwash.onrender.com/signup \
  --data-urlencode 'full_name=Reviewer Demo' \
  --data-urlencode 'email=reviewer+yourname@example.com' \
  --data-urlencode 'phone=08030000000' \
  --data-urlencode 'address=12 Demo Street, Lagos' \
  --data-urlencode 'password=DemoPass123!'
```

```text
303
```

## 3. Create an order with that session

```sh
curl -s -o /dev/null -w '%{http_code}\n' \
  -b cookies.txt \
  -X POST https://apexwash.onrender.com/book \
  --data-urlencode 'service_name=Shirt (Wash and Iron)' \
  --data-urlencode 'quantity=2'
```

```text
303
```

## 4. Read the orders the session is allowed to see

```sh
curl -s -b cookies.txt https://apexwash.onrender.com/api/orders | python3 -m json.tool
```

Captured from a local run:

```json
[
    {
        "id": 1,
        "user_id": 1,
        "customer_name": "Reviewer Demo",
        "customer_phone": "08030000000",
        "delivery_address": "12 Demo Street, Lagos",
        "service_name": "Shirt (Wash and Iron)",
        "quantity": 2,
        "total_cost": 3000,
        "status": "Pending",
        "payment_status": "Unpaid"
    }
]
```

## What this flow demonstrates

| Step | Property it proves |
|---|---|
| 401 without a cookie | The API is authenticated by default, not by opt-in |
| 303 + `Set-Cookie` on signup | Passwords are bcrypt-hashed and the session is HMAC-signed and HttpOnly |
| 303 on `/book` with the cookie | Bookings require a real session; guests are redirected to signup |
| 200 with only this account's orders | Tenant isolation is enforced in SQL, not just in the UI |

The automated suite covers the failure paths that are harder to show by hand:

- `TestSessionTamperingAndAPISecurity` — editing the signed cookie returns 401.
- `TestCustomerOrderPrivacy` and `TestSameNameOrderIsolation` — two customers receive only their own orders, even with identical names.
- `TestReceiptHandler` — another customer's receipt returns 403.

## Notes

- `GET /api/orders` is the only JSON endpoint. Mutations are HTML form endpoints, documented in the README route table.
- Staff credentials are provisioned through environment variables and are not published.
- Service names come from the `services` table; the seeded default includes `Shirt (Wash and Iron)`.
