# Deploy on Oracle Cloud (free tier)

Oracle gives one ARM server for free, without a time limit. It is more than enough for Exit Zero. This guide takes about an hour the first time.

## 1. Create the account

1. Go to https://www.oracle.com/cloud/free/ and sign up. They ask for a card to check that you are a real person. The free tier does not charge it.
2. Pick a **home region** close to you, for example Stockholm or Frankfurt. You can't change it later, and the free ARM servers sometimes run out in busy regions.

## 2. Create the server

In the console: **Compute → Instances → Create instance**.

- **Image:** Canonical Ubuntu 24.04
- **Shape:** Ampere, `VM.Standard.A1.Flex`, with 2 OCPU and 12 GB of memory (the free limit)
- **Networking:** create a new virtual cloud network with a public subnet, and keep "assign a public IPv4 address" on
- **SSH keys:** let Oracle generate a key pair and **download the private key**. You can't download it again later.

Click **Create**, wait until the server is running, and write down its **public IP**.

## 3. Open the web ports

Two places block the ports, and both need to be opened.

**In Oracle:** open the instance → its subnet → the **Default Security List** → **Add Ingress Rules**:

| Source CIDR | Protocol | Destination port |
|---|---|---|
| `0.0.0.0/0` | TCP | 80 |
| `0.0.0.0/0` | TCP | 443 |

**On the server:** connect with SSH (replace the key file and the IP):

```bash
chmod 600 ssh-key.key
ssh -i ssh-key.key ubuntu@YOUR_IP
```

then run:

```bash
sudo iptables -I INPUT 6 -m state --state NEW -p tcp --dport 80 -j ACCEPT
sudo iptables -I INPUT 6 -m state --state NEW -p tcp --dport 443 -j ACCEPT
sudo netfilter-persistent save
```

## 4. Install Docker

```bash
curl -fsSL https://get.docker.com | sudo sh
sudo usermod -aG docker ubuntu
exit
```

Connect again with SSH so the `docker` group takes effect, and check with `docker ps`.

## 5. Get a domain name

HTTPS needs a domain. A free one works:

1. Go to https://www.duckdns.org and sign in.
2. Create a subdomain, for example `exitzero`, and put your server's IP in it.

You now have `exitzero.duckdns.org`. If you buy a real domain later, point its `A` record to the same IP.

## 6. Start Exit Zero

```bash
git clone https://github.com/soulaimanetoujirha-hue/checkpoint-website.git
cd checkpoint-website
```

Create a file called `.env` next to `compose.server.yaml`:

```
DOMAIN=exitzero.duckdns.org
INVITE_CODE=pick-a-code-for-your-friends
```

Then start it:

```bash
docker compose -f compose.server.yaml up -d --build
```

The first build takes a few minutes. Caddy then gets the HTTPS certificate by itself. Open `https://exitzero.duckdns.org`, sign up with the invite code, and you are online.

To watch what happens: `docker compose -f compose.server.yaml logs -f`.

## 7. Update it

When you push new code to GitHub:

```bash
cd checkpoint-website
git pull
docker compose -f compose.server.yaml up -d --build
```

## 8. Backups

The server copies the database every day and keeps the last 14 copies inside the server. Oracle can delete a free server, so keep copies on your own computer too.

On the server:

```bash
cd checkpoint-website
docker compose -f compose.server.yaml cp exitzero:/app/backups ./backups
```

Then on your computer:

```bash
scp -i ssh-key.key -r ubuntu@YOUR_IP:~/checkpoint-website/backups ./exitzero-backups
```

To restore a copy, stop the site, put the file in place of the database and start it again:

```bash
docker compose -f compose.server.yaml stop exitzero
docker compose -f compose.server.yaml cp ./backups/exitzero-2026-12-18.db exitzero:/app/db/exitzero.db
docker compose -f compose.server.yaml start exitzero
```

## 9. Keep the free server alive

Oracle can take back a free server that stays almost unused for 7 days (under 20% of CPU, network and memory). A small site like this one is almost always under that. What most people do:

- **upgrade the account to Pay As You Go.** It stays free as long as you stay inside the free limits, and the idle rule is not applied the same way
- set a **budget alert** of 1 € in Billing, so you get an email if anything ever costs money
- keep the backups from step 8 on your computer anyway
