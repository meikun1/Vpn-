# Legal drafts (NOT legal advice — review with counsel before launch)

These are **starting-point drafts** to satisfy store requirements during
development. Have a qualified lawyer review and localize before production.

---

## Privacy Policy (draft)

**Effective date:** _TBD_ · **Service:** Aurora VPN ("we", "us")

### What we collect
- **Account data:** email address and a hashed password (or OAuth identifier).
- **Subscription data:** plan, status, and a payment-provider reference. We do
  **not** store full card numbers; payments are handled by Stripe / Apple /
  Google.
- **Device data:** a device label, platform, and the device's **public**
  WireGuard key (never a private key). Approximate last-seen timestamp.

### What we do NOT collect (no-logs)
- We do **not** log your browsing history, traffic content, DNS queries tied to
  your identity, originating IP coupled to destinations, or bandwidth tied to
  visited sites. VPN nodes hold only ephemeral public keys and tunnel IPs.

### How we use data
- To authenticate you, provision VPN access, enforce device limits, process
  subscriptions, prevent abuse, and meet legal obligations.

### Sharing
- With sub-processors strictly to run the service (hosting, payment, email).
  We do not sell personal data.

### Your rights (GDPR/CCPA)
- Access, export, correct, and delete your data. Contact: _privacy@…_.
  In-app account deletion removes account and device records.

### Retention
- Account/billing records retained while your account is active and as legally
  required afterward, then deleted.

### Security
- Encryption in transit (TLS) and at rest; passwords hashed (bcrypt); refresh
  tokens stored hashed.

---

## Terms of Service (draft)

1. **Eligibility & lawful use.** You must be of legal age and use the service
   only for lawful purposes. Prohibited: illegal activity, network abuse,
   spam, hacking others, or circumventing laws in your jurisdiction.
2. **Subscriptions & billing.** Plans auto-renew until cancelled. Manage/cancel
   via your app store or account page. Refunds per the applicable store policy
   and our refund policy.
3. **Acceptable use.** No running servers/abuse that degrades the network; fair
   usage applies. We may suspend accounts violating these terms.
4. **No warranty / limitation of liability.** Service provided "as is" to the
   extent permitted by law.
5. **Privacy.** Governed by the Privacy Policy above.
6. **Changes.** We may update these terms; material changes will be notified.
7. **Governing law.** _Jurisdiction TBD._

---

## Data Processing notes (internal)
- Maintain a register of sub-processors (hosting regions, Stripe, email).
- Sign DPAs; document transfer mechanisms (SCCs) for cross-border hosting.
- Implement `/v1/account/export` and `/v1/account` DELETE for data rights.
