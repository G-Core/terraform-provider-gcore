# Representative Terraform Discovery Fixture

This sanitized fixture is representative, not an exact full-project snapshot.
Agents should use it as customer configuration for static discovery, not deployment.
It contains six cluster resources and two deployment resources, not all 38 deployed resources described in the task.
That full resource count was not verified against state.

## Provenance

The structure comes from an internal two-root Kubernetes staging project (a cluster root and a deployment root).
Only its `.tf` files were read: the cluster network, provider and version files, and the deployment provider,
version, ingress and metrics files.

No source state, backups, secrets, variable values files, or Helm values files were fetched.
The fixture rewrites names and inputs rather than copying source configuration verbatim.

## Preserved Topology

- Two independent Terraform roots: `cluster/` and `deploy/`.
- One each of `gcore_network`, `gcore_subnet`, `gcore_router`, `gcore_k8sv2`, `gcore_reservedfixedip`, and `gcore_floatingip`.
- Network-to-subnet references, a router subnet interface with SNAT, and the cluster's dependency on the router.
- Cluster network and subnet references, plus one worker pool.
- Cluster outputs for resource IDs and IP addresses, without any stored values.
- A Gcore kubeconfig data source feeding both Kubernetes and Helm providers in `deploy/`.
- A local `terraform_remote_state` dependency on `../cluster/terraform.tfstate`.
- One namespace and one Helm release, with the reserved IP output passed to sample load-balancer values.
- An independent floating IP resource without an attachment resource.

## Omitted Topology

- Additional ingress and registry pools, their taints and labels, and custom security-group rules.
- The rest of the deployment stack, including registry, certificates, monitoring, logging, RBAC, and token rotation.
- Source Helm templates, real charts and repositories, operational settings, and external integrations.
- SSH keypair references, deployment scripts, and manual operational procedures.

The sample chart and repository are fictional. Inline `yamlencode` values replace external Helm values files.
The Helm constraint uses `>= 3.0.0` for the object-style provider configuration instead of the source's `>= 2.12.0`.

## Sensitive Exclusions

All input names, IDs, addresses, sizes, and versions are synthetic examples, not customer settings.
Project and region IDs use `0` as placeholders, not valid deployment targets.
The subnet and DNS address use the documentation-only `192.0.2.0/24` range.
The chart endpoint uses `example.invalid`.
There are no real resource IDs, customer endpoints, customer resource names, SSH key references, or passwords.
Credential variables are sensitive and have no defaults. No tokens, kubeconfig contents, private keys, or certificates
are stored here; provider references only show the dependency structure.

## State Inventory

`inventory.txt` lists four simulated tracked state and backup paths for discovery exercises.
It is not authoritative state, a verified Git tracking report, or evidence that those files exist.
No state, backup, or provider lockfile is included.
The remote-state path deliberately points to an absent file.

## Validation Limits

Provider schema has not been validated. Terraform formatting checks syntax and layout, not provider compatibility.
No init, validate, plan, apply, cloud command, or provider download is needed or intended.
Missing credentials, absent state, synthetic IDs, and the fictional chart make this unsuitable for deployment.

Run only the local formatting check from this fixture directory:

```sh
terraform fmt -check -recursive .
```

