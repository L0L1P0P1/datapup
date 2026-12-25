# datapup 🐶

Larping Datadog with a local virtualisation lab built on `incus`, `OpenTofu` and `Ansible`.

To be clear, this is a **toy**. Nothing here is production-grade, nobody should run it for real,
and the Datadog thing is just an excuse to give the tools something to do. The actual goal was to
dip a toe into DevOps by breaking **OpenTofu**, **Ansible** and **Kafka** repeatedly, without having to pay
for cloud services.

## What's in the box

```
loadgen ──▶ api ──▶ Redpanda ──▶ stream-worker ──▶ ClickHouse
             │      (Kafka)                            
             ▼                                         
           Valkey                 Prometheus ──▶ Grafana
```

- **loadgen**: pretends to be a bunch of apps spamming logs
- **api** (Go): takes events on `POST /events` and pushes them to Kafka. It also serves
  feature flags (`GET /flags`, `PUT /flags/{flag}`), which live in Valkey
- **Redpanda**: Kafka's single-binary plug-in replacement 
- **stream-worker** (Go): reads events in batches, enriches them and writes them to ClickHouse
- **ClickHouse**: stores everything in `logs.events`, and anything older than 7 days gets deleted
- **Prometheus + Grafana**: metrics and graphs, because what's the point otherwise

## Layout

```
tofu/      creates the incus VMs/containers
ansible/   configures them, one role per service
service/   Go code for api, loadgen and stream-worker
```

## Running it

You'll need: incus, OpenTofu, Ansible and Go.

```sh
# 1. spin up the machines
cd tofu && tofu apply

# 2. build the services
cd ../service && make build

# 3. configure everything
cd ../ansible && ansible-playbook site.yaml
```

Check it's alive:

```sh
curl http://<api-ip>:8765/api/ping
```

## Things I learned

- **OpenTofu (Terraform)**: describing the whole lab declaratively and letting `tofu apply`
  figure out how to get there.
- **Virtualisation**: didn't see this one coming, but `incus` got me curious enough to read up on
  `QEMU`/`KVM` (for the VMs) and `OCI` containers.
- **Ansible**: coming from Nix's declarative, functional world, Ansible felt quirky. It's
  basically an ordered list of steps, so you have to work to keep it idempotent. Still a neat
  automation tool once it clicks.
- **Kafka (Redpanda)**: finally understanding what it's actually for: a buffer between the api
  and the slow stuff, so traffic spikes queue up instead of knocking things over. Genuinely fun.
- **Go concurrency**: I'd used Go before, but juggling consumers, batches and goroutines here
  taught me some new patterns.


## Known limitations

Plenty. For starters:

- single node everything, no auth, IPs hardcoded
- no idea yet what happens when a worker dies mid-batch
- ...

## TODO

- [ ] fix idempotency issues in ansible tasks
- [ ] polish up `loadgen` to have more and better distributed fake logs
- [ ] run multiple stream-workers and watch partitions rebalance
- [ ] kill stuff on purpose and see if events get lost or duplicated
- [ ] consumer lag dashboard in Grafana
