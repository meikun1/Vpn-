# App Store & Google Play submission checklist (VPN apps)

VPN apps face **stricter review** than typical apps. Treat this as part of
"going to prod," not an afterthought.

## Apple App Store

- [ ] Enroll as an **organization** (D-U-N-S number), not an individual.
- [ ] Use the **Personal VPN** / `NetworkExtension` (`NEVPNManager`,
      `NEPacketTunnelProvider`) entitlement. Request the
      `com.apple.developer.networking.networkextension` entitlement.
- [ ] App Review Guideline **5.4**: VPN apps must use the `NEVPNManager` API,
      declare data collection, and **must not sell/share user data** or use the
      VPN to read traffic. Provide a clear justification in review notes.
- [ ] Privacy "Nutrition Label" filled in (App Privacy section). For a no-logs
      VPN, declare minimal data (account email, purchase) and "not linked to
      traffic."
- [ ] Privacy Policy URL + Terms (EULA) URL reachable and accurate.
- [ ] In-App Purchase configured for subscriptions (auto-renewable). External
      payment only where allowed by jurisdiction/Apple rules.
- [ ] Export-compliance: declare use of standard encryption (often qualifies
      for the exemption; file the self-classification / annual report if asked).
- [ ] Demo account + clear test instructions for the reviewer (working sub).

## Google Play

- [ ] Use Android **`VpnService`** API. Declare it in the
      **Health/VPN** Play Console section.
- [ ] Complete the **VpnService declaration**: explain the core purpose is the
      VPN, that you don't collect/redirect data for unrelated purposes, and
      that the app meets the **MASA** (Mobile App Security Assessment)
      expectations where applicable.
- [ ] **Data safety** form: list collected data (email, purchase token),
      encryption in transit, no traffic logging.
- [ ] Foreground service + ongoing notification while the tunnel is up
      (`foregroundServiceType` incl. relevant type on Android 14+).
- [ ] Google Play Billing for subscriptions; handle `purchases.subscriptions`
      RTDN webhooks for renewals/cancels.
- [ ] Target the required `targetSdkVersion`; pass pre-launch report.
- [ ] Privacy Policy URL in store listing + in-app.

## Cross-cutting / legal

- [ ] No-logs claim must be **truthful and demonstrable**; consider an
      independent audit before marketing it.
- [ ] GDPR/CCPA: DPA with sub-processors, data export/delete endpoints,
      records of processing.
- [ ] Some jurisdictions **license or restrict** commercial VPNs
      (e.g. certain regions ban them or require registration). Confirm legality
      in each launch market and for node-hosting locations.
- [ ] Clear refund policy aligned to store rules + Stripe.
- [ ] Security review / pentest of control-plane and node images.

## Pre-submission technical gates

- [ ] DNS-leak, IPv6-leak, WebRTC-leak tests pass on all platforms.
- [ ] Kill switch verified (no traffic when tunnel drops).
- [ ] Reconnect on network change (Wi-Fi ↔ cellular) verified.
- [ ] Load test of control-plane config-issuance path.
