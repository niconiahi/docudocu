# [DOCU-027] Backend: Payment Platform Setup

## Summary

Set up LemonSqueezy (or Paddle) for payment processing.

## Context

LemonSqueezy handles payment, VAT/taxes, and can trigger webhooks on purchase.

## Acceptance Criteria

- [ ] Create LemonSqueezy account
- [ ] Create product: "Docudocu License" - $50 one-time
- [ ] Configure checkout page
- [ ] Set up webhook for `order_created` event
- [ ] Test purchase flow end-to-end
- [ ] Configure thank-you page to show license key

## Product Setup

### Product Details

- **Name**: Docudocu License
- **Price**: $50 USD (one-time)
- **Description**: Lifetime license for Docudocu - local documentation context provider for LLMs

### Checkout Configuration

- Enable email collection
- Custom thank-you page with license key display
- Receipt email with license key

## Webhook Configuration

### Endpoint

```
POST https://your-backend.com/api/webhooks/lemonsqueezy
```

### Events to Subscribe

- `order_created` - Primary event for license generation

### Webhook Payload (LemonSqueezy)

```json
{
  "meta": {
    "event_name": "order_created",
    "webhook_id": "wh_xxx"
  },
  "data": {
    "type": "orders",
    "id": "1234",
    "attributes": {
      "store_id": 12345,
      "customer_id": 67890,
      "order_number": 1001,
      "user_name": "John Doe",
      "user_email": "john@example.com",
      "status": "paid",
      "total": 5000,
      "currency": "USD",
      "created_at": "2026-01-27T12:00:00Z"
    }
  }
}
```

### Webhook Signature Verification

```typescript
import crypto from 'crypto';

function verify_webhook(payload: string, signature: string, secret: string): boolean {
  const hmac = crypto.createHmac('sha256', secret);
  const digest = hmac.update(payload).digest('hex');
  return crypto.timingSafeEqual(
    Buffer.from(signature),
    Buffer.from(digest)
  );
}
```

## Thank You Page

Custom redirect URL with license key:

```
https://docudocu.dev/thanks?license_key={LICENSE_KEY}
```

Or use LemonSqueezy's built-in thank-you page with custom content.

## Testing

### Test Mode

1. Enable test mode in LemonSqueezy
2. Use test card: `4242 4242 4242 4242`
3. Verify webhook is called
4. Verify license key is generated
5. Verify email is sent

### Production Checklist

- [ ] Test mode purchases work end-to-end
- [ ] Webhook signature verification works
- [ ] License key appears on thank-you page
- [ ] License key appears in receipt email
- [ ] License key works with `docudocu activate`

## Alternative: Paddle

If LemonSqueezy doesn't work out:

- Similar setup process
- Different webhook format
- Built-in license key generation (optional)

## Sub-tasks

- [ ] Create LemonSqueezy account
- [ ] Set up store and product
- [ ] Configure checkout appearance
- [ ] Configure webhook endpoint
- [ ] Test purchase in test mode
- [ ] Verify license generation
- [ ] Configure thank-you page
- [ ] Test with real payment (small amount first)
- [ ] Document refund process

## Dependencies

- DOCU-026 (license generation backend)

## Labels

`backend`, `payment`, `business`

## Estimate

3-4 hours
