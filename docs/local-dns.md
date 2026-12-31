# Local DNS

Open **DNS → Local DNS** as an administrator. Local DNS is off by default. Starting with v1.4.1, **Start Local DNS** installs BIND9 and its utilities on both Debian/Ubuntu (APT) and supported Enterprise Linux systems (DNF). On APT systems, package lists must be ready. If BIND9 already runs on the server, decide how to migrate its configuration before freeing port 53. Mini Panel runs its own systemd unit and leaves the existing BIND zone files alone.

**System requirements (v1.4.1 and later):** RPM primary support uses the native BIND packages, the `named` account, `/etc/named/mpn` for configuration and `/var/named/slaves/mpn` for writable data. It restores SELinux labels without disabling SELinux. On Debian and Ubuntu, existing `/etc/bind/mpn` configurations and the `bind` account are unchanged. The primary and secondary agent must run on separate hosts. **In v1.4.0**, the primary still requires Debian or Ubuntu; RPM-based Enterprise Linux is supported only as a secondary. Upgrade to v1.4.1 or later before using it on AlmaLinux, Rocky Linux, CentOS Stream or RHEL.

Allow inbound UDP and TCP on port 53 in the host firewall and in your VPS provider's firewall. Keep TCP available between primary and secondary nameservers for zone transfers.

## Alpine 3.25 (next release candidate)

The Alpine primary uses native BIND and OpenRC. Alpine AMD64 and ARM64 are also supported by the candidate secondary agent, tested with 256 MiB RAM. The secondary does not require Mini Panel and needs no additional agent management port: allow DNS over TCP/UDP 53 and SSH only as needed for installation. The agent uses a dedicated OpenRC service; check it with `rc-service mpn-dns-agent status` or `mpn-dns-agent status`. Consult local logs under the agent's configured log directory instead of systemd's journal. Use the signed release containing Alpine support when it ships; the currently published stable agent may not support Alpine yet.

## Serve a zone

1. Create a **Primary zone**. Enter the domain and its primary nameserver. For a nameserver inside the zone, also supply its IP so the zone contains the nameserver's A or AAAA record.
2. Select **Manage** to add website, mail, and verification records. Mini Panel keeps the SOA serial and checks the new configuration with BIND before applying changes.
3. Query each nameserver directly for the SOA record over UDP and TCP. When both respond as expected, set the delegation at the registrar. Register glue records there when the nameservers sit inside the delegated domain.

For example, run these commands with your own IP address and domain.

```sh
dig @192.0.2.10 example.com SOA +norecurse
dig @192.0.2.10 example.com SOA +norecurse +tcp
```

## Add a secondary server with the DNS agent

Use the separate `mpn-dns-agent` release binary on the secondary. The agent supports Debian and Ubuntu with APT and AlmaLinux, Rocky Linux, CentOS Stream and RHEL with DNF. It installs BIND and its utilities when needed and runs a dedicated authoritative DNS service. The VPS does not need Mini Panel, the Fleet agent, a web UI, or a Fleet Hub.

In Mini Panel, open **DNS → Local DNS → Secondary servers**. Enter the secondary IP and a root SSH username and password. Compare the SSH fingerprint shown by Mini Panel with the fingerprint from your VPS console before confirming. Mini Panel streams each stage to the page while it verifies the signed agent release, installs the agent and joins the secondary. Set the optional primary IP if the secondary needs to use a different address than the primary's outbound SSH address. The primary must be able to reach TCP port 22 on the secondary, and the secondary must already allow password login for the selected root account.

The installation uses the agent from the latest signed release. Keep the page open during installation. After the agent reports that it is running, refresh the list, assign it to a zone and check synchronization.

Under **Manual setup**, enter the secondary and primary IPs and download the enrollment JSON. Transfer it securely to the secondary, install the release binary and run `sudo mpn-dns-agent join < mpn-dns-enrollment.json`. The file contains the TSIG key. Remove your temporary copies after joining.

On the primary, select the saved secondary IP when configuring a zone. Use **Check secondary sync** in that zone to compare the secondary’s authoritative SOA serial against the saved primary serial. The secondary needs to accept DNS queries from the primary on UDP port 53 for this check.

The CLI workflow is also available.

1. On the secondary, download `mpn-dns-agent_linux_amd64` or `mpn-dns-agent_linux_arm64` for the server architecture. Verify the asset against the signed checksums from the same release and install it at `/usr/local/bin/mpn-dns-agent`.
2. Allow inbound UDP and TCP port 53 on both servers. Choose a stable secondary source IP that the primary sees for transfers, which may be the VPN or NAT address. Confirm the secondary SSH host key before connecting.
3. With Local DNS already enabled on the primary, enroll the secondary once. This example sends the enrollment directly over SSH and keeps its private TSIG key out of command-line arguments and shell history.

   ```sh
   sudo mpn localdns agent-enroll 192.0.2.20 192.0.2.10 |
     ssh -T root@192.0.2.20 /usr/local/bin/mpn-dns-agent join
   ```

   The first IP is the secondary and the second is the primary as reached from the secondary. The catalog belongs to the secondary IP. Enrolling an IP that already has a legacy secondary changes transfers for that IP to require TSIG, so install and join the agent before relying on the migrated secondary.

4. In **DNS → Local DNS → Manage** on the primary, set the zone’s secondary nameserver and enter the same secondary IP in the transfer field. BIND publishes matching zones to that agent’s catalog. The secondary picks up added or removed zones and transfers records automatically. Edit records on the primary.
5. Compare the SOA serial and records returned by both servers before delegating at the registrar. `mpn-dns-agent status` checks the service on the secondary. Use `journalctl -u mpn-dns-agent` for transfer diagnostics.

The agent uses BIND's native catalog and zone transfers authenticated with TSIG. Zones already transferred can continue to serve during a primary outage until the relevant SOA expiry. Existing BIND services that are enabled or active must be migrated separately before the agent takes port 53.

To disconnect a secondary, first change the affected delegations if necessary. Run `sudo mpn localdns agent-revoke SECONDARY_IP` on the primary to revoke its catalog and transfer access. Run `sudo mpn-dns-agent stop` on the secondary to stop serving its locally cached zones.

Cloudflare zones stay in **DNS → Cloudflare**, including zones for websites hosted elsewhere. Local zones are managed independently of website creation and deletion. Stopping Local DNS keeps the configuration for the next start.
