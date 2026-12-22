# Local DNS

Open **DNS → Local DNS** as an administrator. Local DNS is off by default. On a fresh Debian or Ubuntu server, **Start Local DNS** installs BIND9 if the APT package lists are ready. If BIND9 already runs on the server, decide how to migrate its configuration before freeing port 53. Mini Panel runs its own systemd unit and leaves the existing BIND zone files alone.

Allow inbound UDP and TCP on port 53 in the host firewall and in your VPS provider's firewall. Keep TCP available between primary and secondary nameservers for zone transfers.

## Serve a zone

1. Create a **Primary zone**. Enter the domain and its primary nameserver. For a nameserver inside the zone, also supply its IP so the zone contains the nameserver's A or AAAA record.
2. Select **Manage** to add website, mail, and verification records. Mini Panel keeps the SOA serial and checks the new configuration with BIND before applying changes.
3. Query each nameserver directly for the SOA record over UDP and TCP. When both respond as expected, set the delegation at the registrar. Register glue records there when the nameservers sit inside the delegated domain.

For example, run these commands with your own IP address and domain.

```sh
dig @192.0.2.10 example.com SOA +norecurse
dig @192.0.2.10 example.com SOA +norecurse +tcp
```

## Add a secondary server

Set the secondary nameserver and its transfer IP on the primary zone. On an existing VPS with Mini Panel and Local DNS enabled, create a **Secondary zone** for the same domain and enter the primary server's IP. BIND transfers the records. Edit them on the primary and compare the SOA serial returned from the two servers before delegating to both.

Cloudflare zones stay in **DNS → Cloudflare**, including zones for websites hosted elsewhere. Local zones are managed independently of website creation and deletion. Stopping Local DNS keeps the configuration for the next start.
