# [DOCU-026] Backend: License Generation

## Summary

Implement serverless function to generate signed license keys.

## Context

When a user purchases, the payment platform webhook calls this function to generate a license key.

## Acceptance Criteria

- [ ] HTTP endpoint: `POST /api/generate-license`
- [ ] Validates webhook signature (platform-specific)
- [ ] Extracts email from payment payload
- [ ] Generates signed license key (Ed25519)
- [ ] Returns license key in response
- [ ] Stores license record in database (for support/lookup)
- [ ] Sends email with license key (via payment platform or separate)

## Technical Notes

Deployment: Cloudflare Workers / Vercel Edge / AWS Lambda

```go
// Or TypeScript if preferred for serverless
func generate_license(email string) string {
    payload := License{
        Email:     email,
        LicenseID: "lic_" + uuid.NewString()[:12],
        Product:   "docudocu",
        IssuedAt:  time.Now().UTC(),
    }
    
    payload_bytes, _ := json.Marshal(payload)
    signature := ed25519.Sign(private_key, payload_bytes)
    
    return base64.RawURLEncoding.EncodeToString(payload_bytes) +
           "." +
           base64.RawURLEncoding.EncodeToString(signature)
}
```

### TypeScript Version

```typescript
import { sign } from '@noble/ed25519';

interface License {
  email: string;
  license_id: string;
  product: string;
  issued_at: string;
}

async function generate_license(email: string): Promise<string> {
  const payload: License = {
    email,
    license_id: `lic_${crypto.randomUUID().slice(0, 12)}`,
    product: 'docudocu',
    issued_at: new Date().toISOString(),
  };
  
  const payload_bytes = new TextEncoder().encode(JSON.stringify(payload));
  const signature = await sign(payload_bytes, PRIVATE_KEY);
  
  const payload_b64 = base64url_encode(payload_bytes);
  const sig_b64 = base64url_encode(signature);
  
  return `${payload_b64}.${sig_b64}`;
}
```

### Webhook Handler

```typescript
export async function POST(request: Request) {
  // Verify webhook signature
  const signature = request.headers.get('x-signature');
  if (!verify_webhook(signature, await request.text())) {
    return new Response('Invalid signature', { status: 401 });
  }
  
  const body = await request.json();
  const email = body.data.attributes.user_email;
  
  // Generate license
  const license_key = await generate_license(email);
  
  // Store in database
  await db.insert('licenses', {
    email,
    license_key,
    created_at: new Date(),
  });
  
  // Return (or send via email)
  return Response.json({ license_key });
}
```

## Security

- [ ] Private key stored in environment variable (never in code)
- [ ] Webhook signature verification
- [ ] Rate limiting
- [ ] Input validation

## Database Schema

```sql
CREATE TABLE licenses (
  id TEXT PRIMARY KEY,
  email TEXT NOT NULL,
  license_id TEXT NOT NULL UNIQUE,
  license_key TEXT NOT NULL,
  order_id TEXT,
  created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

## Sub-tasks

- [ ] Generate Ed25519 key pair
- [ ] Store private key securely
- [ ] Implement license generation function
- [ ] Implement webhook handler
- [ ] Implement webhook signature verification
- [ ] Set up database (Turso/Planetscale/Supabase)
- [ ] Deploy to serverless platform
- [ ] Add tests

## Dependencies

- Ed25519 key pair generation (one-time setup)

## Labels

`backend`, `licensing`

## Estimate

4-5 hours
