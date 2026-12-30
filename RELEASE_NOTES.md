# Release Notes — pqcota


Records the **goals** and **results** per version. Updated as versions advance, newest on top.

Sections are split by the **kind** of content — **What was built** · **What was learned** ·
**What was fixed**. A defect is not dressed up as a feature; it gets its own section, which states
three things: **what was wrong · which version it entered in · what came out wrong** (if nothing came
out wrong, it says so). **Sections of already-published versions do not have their facts changed.**
What happened when, and which version a defect entered in, are not rewritten later; a defect is
recorded in the version that fixed it, naming where it started.

**Wording and length, however, may be revised** — bringing prose in line with a later style, or
shortening a section that runs long for its weight (this is what happened to v0.6.4 and v0.6.5, which
changed nothing but wording). One test decides it: **what the reader learns must not change; how it is
said may.**

**Whether to cut a separate patch release is a distinct call.** The criterion is not a version-number
rule but *how long a known defect would sit in the latest release*. If the next minor is far off, cut the
patch (v0.1.3 did). If it ships shortly, carry the fix there — a release that lives for hours only adds
history. Either way the "What was fixed" section names **which version it entered in**, so the record is
the same.

---

## Roadmap — Upcoming releases (planned)

Directional, not fixed. Each version is promoted to a proper section per the rule above once started/completed. The **Windows CNG runtime is introduced in stages** , not all at once.

- **CNG provisioning (planned · version TBD)** — **substrate generalization first** (moving past the POSIX-file assumption — Windows uses the registry/GPO, which doesn't fit `/opt/pqcota` file staging or file-removal rollback) → `renderCNG`. The generalization is done together with that implementation (no speculative abstraction). Where to draw the seam is still undecided.

- **Observing OpenSSL on Windows (planned · version TBD)** — `pqcota-nodescan` has a single
  implementation today and it reads `/proc`. Run it on Windows and it emits a gap rather than an empty
  result, but it **cannot observe**. What is needed is swapping two pieces: finding the loaded modules
  (`procmaps.go` → the Toolhelp32 module list) and pulling strings out of a binary (`elfstrings.go` →
  PE). **Fork detection (`registry.MatchFork`) takes only the extracted strings, so it is reused
  as-is** — the same shape the jvm reconnaissance took, per-OS I/O over shared pure matching. Which
  collector runs on which OS is in the [command reference](https://github.com/randyinthedev-hash/pqcota-discovery/blob/main/cmd/README.md).

- **Accepting the provider ecosystem (under review · version TBD)** — choosing which provider to use, and obtaining its file, is done by whoever writes the plan. What this repo does is **write the configuration file that activates that provider**. Today it only knows one shape, `activate`+`module` — and since each provider demands different settings, it cannot yet produce one for OpenSSL's own `fips` module (which has to pull in the file `fipsinstall` generates) or for pkcs11-provider (which needs additional entries such as the driver path). What each candidate would additionally require, along with provider observation and the HSM axis, is still being worked out.

- **Separating the traffic-observation cadence (planned · version TBD)** — assets and communication edges are observed on different cadences. Today they are bound into one playbook, so seeing more edges means re-running the `/proc` sweep and the JVM attach along with it. `discover.yml` is left alone and a playbook that runs netcap in rounds is **added**. What has to be solved along with it is **merging repeated observations**: the count from one capture is recorded (`observed_count`), but counts across several capture rounds are not merged, `first_seen` and `last_seen` are filled by nobody, and the merge key differs in three places.

- **Scope classification for the edge peer (planned · version TBD)** — when an observation meets a node that is not in the scope master, the design says to send it to a **registration request** — yet **the classifier (`ClassifyObserved`) exists and nothing calls it.** An unregistered peer stays as an address in `dst_addr`, visible on screen but never collected. This is the only automatic way to surface a node the operator failed to register, and it is not connected today.

- **Observing communication on Windows (planned · version TBD)** — `pqcota-netcap` is Linux-only, so on
  Windows **no binary is produced at all**. That node's completeness map therefore never records "NETWORK
  layer not observed", and on screen it looks like a node with no communication. The dissection layer
  knows nothing about the OS, so only the piece that obtains frames has to be swapped. Npcap is not taken
  because its driver stays on the node; the built-in `SIO_RCVALL` is (mostly IPv4, no loopback). 

- **Release signing (partly delivered in v0.14.0 · rest version TBD)** — from v0.14.0 every release carries a **per-file SHA-256 manifest** (`pqcota-release-manifest.json`: every file inside every bundle with its SHA-256, version and module hashes, and each repository's tag commit) and **GitHub build provenance attestations** for every asset and every program inside the bundles, signed by the release workflow. They are checked with `sha256sum`, the manifest, and `gh attestation verify` against the expected repository, workflow, tag and commit ([build guide](docs/build.md#check-what-you-downloaded)). What is still planned is a signature that can be checked **without GitHub and without network access**: the ed25519 signature and `pqcota-verify-bundle` settled in the collector deployment design.

- **Observing and provisioning other Unix systems (planned · version TBD)** — observation and generation work end to end on Linux only. The collectors read `/proc` and ELF files and capture packets with `AF_PACKET`, all Linux mechanisms; on other systems they report a gap rather than an empty result. The matching that decides what was found (fork detection, the ruleset, plans and approvals) does not depend on the OS, so the work is swapping the pieces that read the system, as for Windows: finding the loaded libraries, reading the binary format, attaching to a JVM, and capturing packets. The generated playbooks stage files under `/opt/pqcota` and `/etc/pqcota` and run with privilege escalation; on each new system those paths, the privilege model and the restart hooks have to be checked too. The first system is not decided. Observation on a system counts as done when results collected there are matched correctly, and provisioning when the generated playbooks are applied there and rolled back; only what was confirmed that way is listed. When a system is chosen, this item is split per system.

### Not on the roadmap — deliberately

These are **boundaries**, not directions. Written down so no one waits for them.

| Not built | Instead |
|---|---|
| **Fleet orchestration** — drain · rolling · health gates | Standard Ansible playbooks come out, so your deployment tooling drives them |
| **Remote execution engine** — resident agents, push channels | You run the generated artifacts on your own substrate |
| **Source / artifact CBOM scanner** | CI already has the source. CycloneDX from CBOMkit and friends is **ingested** instead |
| **Dynamic tracing** (eBPF · ltrace) | Invasive, so it isn't done. Observing the actual negotiation on the wire was chosen instead |
| **Verdicts and scoring** — "risky" grades | Only observed facts are emitted. What to change, and when, is yours to decide |
| **An admin screen for entering values by hand** | These arrive as files (`hosts.csv`, `scope-assets.csv`, machine profiles, the finalized plan JSON, `pqcota-declare`). Build a screen and a review queue and an approve button follow, and both are explicitly excluded by the architecture. At that moment an observation tool becomes an adjudication tool |


---

## v0.30.0 — JCA fragments no longer claim to set TLS groups (2026-12-30)

> **Before upgrading, keep the rollback playbooks you already have.** The generated JCA fragment has changed. On a node
> where one JCA action uses a generated fragment and another carries its own `config_artifact`, the two were the same
> file if that text was the fragment v0.29.1 generates. Now they differ, so each goes to its own path,
> `/etc/pqcota/java.security.<action id>.pqcota`. **A rollback playbook generated by v0.30.0 then removes only the new
> paths, and the file that an earlier playbook placed at `/etc/pqcota/java.security.pqcota` stays.** To undo an earlier
> deployment, run the rollback playbook generated by the version that made it. The new rollback does not delete the old
> shared path, because another plan may have placed the file there.
>
> **Two exit statuses change. Automation that stops on a non-zero status is affected.**
>
> - **0 to 3:** a plan that exited 0 on v0.29.1 and has a JCA **config-only** action at L2 or L3. On v0.29.1 such an
>   action passed when the tool generated its fragment for a KEM target, or when its own fragment named a PQC group for
>   the target. The action cannot turn on a hybrid group either way. Config-only actions that were already incomplete,
>   such as those with a signature target, still exit 3.
> - **3 to 0:** a JCA **provider injection** whose own fragment has its `jdk.tls.namedGroups` line commented out or
>   naming only classical groups. If the plan has another blank, such as an empty slot, a placeholder class, no
>   registration line or a missing hook, it still exits 3.
>
> Run `pqcota-provision` of this version on the plans your automation uses and read stderr. For a config-only action:
> if the node's TLS already offers a hybrid group by default, drop the action; otherwise plan a JDK upgrade or a proxy.

**Goal** — make the generated JCA fragments, and the verdicts on them, say what they can really do. We measured that
neither the JDK's own TLS (SunJSSE) nor Bouncy Castle's (BCJSSE) reads `jdk.tls.namedGroups` from `java.security`. **The
contract, the ruleset version, the fingerprints and the database are unchanged**, and so is every OpenSSL fragment.

### Fixed

- **The generated JCA fragments wrote a group line that nothing reads.** *Which version it entered in:* v0.1.0. *What
  came out wrong:* the file looked as if it turned on X25519MLKEM768, and a config-only action, which contained nothing
  else, exited 0. The line is gone. A config-only fragment now holds comments only and is still placed at the same path,
  so that hooks which read the file keep working. Text that a plan carries in `config_artifact` is placed as it is.
- **The group line decided the verdict on JCA actions.** *Which version it entered in:* v0.29.1 for fragments that a
  plan carries. *What came out wrong:* the statuses listed at the top. The line no longer counts, whatever it says. The
  checks on the registration lines and on the target algorithm stay.
- **The text about slot 2 promised too much.** *Which version it entered in:* v0.1.0. *What came out wrong:* the
  injection fragment said that slot 2 makes PQC algorithms go to the new provider first, and the fragment, the notice on
  stderr, the example output and the guide said that the services of the displaced provider move to the new one. Neither
  holds in general. With BC 1.85 in slot 2 on Temurin 21.0.13, all three ML-DSA services came from SUN in slot 1, and no
  provider was left for two of the 19 services of `SunRsaSign`. The text now says that the line takes over slot 2 and
  that the selected provider depends on the algorithm and the service type.
- **The example script `verify-registration.sh` named the wrong provider for the target algorithm.** *Which version it
  entered in:* v0.1.0. *What came out wrong:* it printed the last provider that registers the algorithm, not the one the
  JVM selects, and mixed service types in one line. With BC in slot 2 on Temurin 21.0.13 it said SunJCE for ML-KEM, where
  the JVM selects BC. It now lists each service type, asks the JVM's own API which provider is selected, and shows
  separately which providers register it. Only the example is affected.

### What exit status 0 means for a provider injection

The registration requirements that can be seen in the plan are met. It does not mean that the provider is registered on
the node, or that TLS changes. New notices on stderr say so; **they do not change the exit status**:

- **TLS groups.** The fragment specifies a provider registration and does not change the groups the JDK's own TLS offers.
  Only a TLS provider that takes its place, such as BCJSSE, brings its own. Offering a hybrid group is not yet
  negotiating one.
- **BCJSSE without BC.** When the fragment specifies BCJSSE but not the Bouncy Castle provider, check whether the target
  JVM already registers BC. Without it, the default TLS stayed on SunJSSE, and the application saw no error.
- **Slot 2 without the JAR.** The notice about slot 2 now says what is lost when the JVM cannot find the class.

### What was measured

New JVMs of Temurin 8u492, 11.0.31, 17.0.19, 21.0.13, 24.0.2 and 25.0.5, with Bouncy Castle 1.85. The groups were read
from the ClientHello.

| Setting | JDK's own TLS (SunJSSE) | BCJSSE |
|---|---|---|
| `jdk.tls.namedGroups` in `java.security` | no effect | no effect |
| Without any setting | only 25.0.5 offers X25519MLKEM768 | all six offer X25519MLKEM768 |
| The value the tool used to generate, as a JVM option | 8 fails to start TLS; 11 to 24 offer only x25519; 25 offers both | read |

- **BCJSSE without BC:** the default TLS stayed on SunJSSE on all six. With BC registered before or after it, the default
  TLS was BCJSSE.
- **Slot 2 without the JAR:** on 17.0.19, 21.0.13, 24.0.2 and 25.0.5 no provider was left to generate RSA keys. On 8 and
  11 SunJSSE did it.

**Not measured:**

- which group is negotiated with BCJSSE;
- BCJSSE together with the FIPS provider, including BCJSSE registered with the argument `fips:BCFIPS`. The notice about
  BCJSSE without BC is not given when the fragment also specifies BCFIPS. **That the notice is absent does not show that
  the combination works.** Check on the target JVM which provider serves the default TLS.

### Library

`pkg/provisioning` gains `ProviderTLSNotices` and `ProviderTLSNoticesAt`.

### Verified

- We compared the published v0.29.1 with this version on the same 52 plans, each run in five ways (default,
  `--level l1`, `--level l3`, `--rollback`, `--rollback --level l1`). Of the 260 runs, the playbook differs in 27, all
  from the 9 plans that place a generated JCA fragment, and only inside that fragment. All 104 rollback runs are the same
  byte for byte, with the same stderr and status. The exit status changes for two plans, as described at the top.
- 31 more plans, run the same five ways, cover the statuses that must stay 3 (a commented or classical-only group line
  together with an empty slot, a placeholder, no registration line, a signature target or missing hooks), fragments of
  v0.29.1 and v0.10.0 stored in a plan, the BCJSSE notice, and the paths of the rollback described at the top.
- Stored fragments are recognised by the text that the published binaries produced. That text is the same in every
  release from v0.7.2 to v0.10.0, and in every release from v0.10.1 to v0.29.1. Releases before v0.7.2 published no
  control-side archive and were not checked. A stored fragment is placed byte for byte.
- The rollback described at the top was carried out with Ansible on real files, for both kinds of JCA action.
- The new generated fragments were loaded by new JVMs of the six Temurin versions above. The config-only fragment changed
  nothing, and the injection registered BC and left the groups of SunJSSE as they were.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.30.0` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.30.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.30.0, the pqcota-discovery tag commit `4f493ac` and `dirty=false`;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.30.0` and
    the tag commit `4346be6`. For six representative files, a copy with one byte changed, the `v0.29.1` tag and the
    `v0.29.1` commit were each refused.
- **The released `pqcota-provision`.** The 260 runs and the 31 more plans above were repeated with the released v0.29.1 and
  v0.30.0 programs, with the same results. So were the deployments and rollbacks with Ansible: the rollback of v0.30.0
  left the file at the old shared path, and the rollback of the released v0.29.1 removed it.
- **The released programs on running JVMs.** The fragments that the released program generates were loaded by the six
  Temurin versions again, with the same results. The released `pqcota-jvmscan`, `pqcota-ingest`, `pqcota-inventory` and
  `collector.jar` ran the eleven cases described under v0.29.0, with Java 8, 11, 17 and 21. The collected variants and the
  inventory lines are the same as with v0.29.1.
- **The published modules.** The `v0.30.0` modules of pqcota-inventory and pqcota-provisioning, downloaded through the Go
  module proxy and checked against the checksum database, passed their own tests of the `history` and `provisioning`
  packages with the in-memory store and PostgreSQL (119 passed, none failed or skipped). They include the test with the 16
  stored fragments of published versions.

---

## v0.29.1 — Provisioning warnings read the config fragment that is placed (2026-12-30)

> **`pqcota-provision` can now exit with status 3 for a plan that exited 0 on v0.29.0.** This concerns only plans that
> carry their own config fragment (`config_artifact`) in an action at L2 or L3. **Automation that stops on a non-zero
> status will stop on such a plan.** The playbook is still printed, and it is byte for byte the same as before.
>
> The status goes from 0 to 3 when the plan's own fragment:
>
> - **OpenSSL:** has its `Groups` line commented out, has none, or has one that offers no group for the target algorithm.
>   That includes a group taken out again (`DEFAULT:-X25519MLKEM768`) and a list written with commas, which OpenSSL
>   ignores;
> - **JCA:** has its `jdk.tls.namedGroups` line commented out or naming no group for the target; or, in a config-only
>   action, has no such line;
> - **JCA provider injection:** has no active `security.provider.<n>` line, still holds a placeholder such as
>   `<acme: …>` instead of a class name, or leaves any slot empty, even when other slots register a provider. The last
>   value written for a slot counts. The JDK stops reading its provider list at an empty slot, so the warning names the
>   lowest one.
>
> Before upgrading, run `pqcota-provision` of this version on the plans your automation uses and read stderr: each
> warning names the action and the line. Correct the fragment, or pass `--allow-incomplete` where the setting is made
> somewhere else. That flag passes over every blank in the plan, not only this one.

**Goal** — make the warnings of `pqcota-provision` describe the playbook it prints. When an action carries its own config
fragment, the playbook places that text, but the warnings assumed the fragment the tool would have generated. **The
playbook, the contract, the ruleset version, the fingerprints and the database are unchanged.** Only `pqcota-provision`
behaves differently; there is no order to upgrade in, and one release is five tags, as before.

### Fixed

- **Four warnings did not read the fragment that is placed.** *Which version it entered in:* v0.1.0, and v0.7.0 for the
  target algorithm warning. Exit status 3 came with v0.7.0. *What came out wrong,* in both directions:
  - **Problems that were not there, with status 3.** A fragment that names a PQC group was reported as having its
    `Groups` line commented out when the plan gave no `target_algorithm`. A fragment with a provider class was reported
    as having a placeholder. These now exit 0.
  - **Problems that were there, with status 0.** They are the cases listed at the top.
  - **The wrong slot.** `pqcota-provision` always said that `security.provider.2` is taken over, also when the fragment
    registers the provider in slot 3. The notice now names the slots in the fragment, without those after an empty
    slot, which the JDK does not read. The notice does not change the status.
- **An action at L1 got the same warnings, although L1 places no fragment.** The level is now decided for each action as
  the playbook decides it: the action's own `automation_level` first, then `--level`. An L1 action next to an L2 action
  on one node no longer counts as two different fragments. An L1 action that exited 3 only for this now exits 0.

### How a missing group line is judged

We read the groups that real clients offer:

| Client | Without the line | Verdict |
|---|---|---|
| OpenSSL 3.0.13 with oqsprovider | no hybrid group is offered | incomplete: the plan does not say which version the node runs |
| OpenSSL 3.5.9 | X25519MLKEM768 is offered by default | the same, for the same reason |
| Temurin 8, 11, 17, 21, 24 and 25, the JDK's own TLS | the line has no effect in `java.security`, so leaving it out changes nothing. 25.0.5 offers X25519MLKEM768 without any setting; the others offer no hybrid group | no warning for a provider injection |

The order in an OpenSSL list was read the same way on 3.5.9: `-name` removes a group named before it, and naming the group
again after that adds it back.

### Library

`pkg/provisioning` gains `TargetAlgorithmWarningsAt`, `ProviderClassWarningsAt`, `ProviderSlotWarningsAt` and
`ConfigConflictWarningsAt`, which take the default level. The functions without `At` stay and use L2, the default of
`--level`.

### Verified

- We compared v0.29.0 and this version on 52 plans, each run in five ways (default, `--level l1`, `--level l3`,
  `--rollback`, and `--rollback --level l1`): the playbooks were identical in all 260 runs, and so were the warnings and the
  status of every rollback. The 14 example plans of the repository keep their status.
- Tests cover each case above at L2 and at L1, a plan that mixes levels on one node, and the exit status of the built
  command.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.29.1` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.29.1 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.29.1, the pqcota-discovery tag commit `b1ac9f5` and `dirty=false`;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.29.1` and
    the tag commit `9de6c65`. For six representative files, a copy with one byte changed, the `v0.29.0` tag and the
    `v0.29.0` commit were each refused.
- **The released `pqcota-provision`.** The 260 runs above were repeated with the released v0.29.0 and v0.29.1 programs: the
  playbooks and the rollbacks were identical again. Every playbook, warning and status of the released v0.29.1 is the
  same as from a build of its tag commit. For the plans with an empty provider slot, the warning names the lowest empty
  slot and the registrations after it, and the notice lists only the slots before it.
- **The released programs on running JVMs.** The released `pqcota-jvmscan`, `pqcota-ingest`, `pqcota-inventory` and
  `collector.jar` ran the eleven cases described under v0.29.0, with Java 8, 11, 17 and 21. The collected variants and the
  inventory lines are the same as with v0.29.0.
- **The published modules.** The `v0.29.1` modules of pqcota-inventory and pqcota-provisioning, downloaded through the Go
  module proxy and checked against the checksum database, passed their own tests of the `history` and `provisioning`
  packages with the in-memory store and PostgreSQL (115 passed, none failed or skipped).

### Known, not changed here

- **The JCA fragment that the tool generates also writes `jdk.tls.namedGroups` into `java.security`**, where the JDK's own
  TLS does not read it. **Moving the value to a system property is not a way around this.** We started a client of the JDK's
  own TLS with the generated value, `-Djdk.tls.namedGroups=X25519MLKEM768,x25519`, and read the groups it offered:

  | Temurin | Without any setting | With the system property |
  |---|---|---|
  | 1.8.0_492 | no hybrid group | TLS fails to initialise |
  | 11.0.31, 17.0.19, 21.0.13, 24.0.2 | no hybrid group | only `x25519`: still no hybrid group, and the other classical groups are gone |
  | 25.0.5 | X25519MLKEM768 and the classical groups | X25519MLKEM768 and `x25519` |

  JDK 25.0.5 offers the hybrid group by default, so it needs neither. Registering the provider is not affected. Bouncy
  Castle's TLS (BCJSSE) was not measured.
- The tool reads the lines of a fragment, not how it is loaded: it does not check that the sections of `openssl.cnf` refer to
  one another, or what an `.include` brings in.

---

## v0.29.0 — JCA observations carry the JDK version and each provider's version (2026-12-20)

**Goal** — show which JDK and which provider versions a Java deployment runs, not only which providers are present
([pqcota#12](https://github.com/randyinthedev-hash/pqcota/issues/12)). A finding said `providers=12` but not whether
the JDK was 17.0.19 or 21.0.13, or whether Bouncy Castle was 1.79 or 1.85. Each JVM variant now carries the JDK as two
sources report it and the full provider chain with versions. The same release changes how stored snapshots are told
apart: a new content fingerprint (v2) whose fields carry their lengths, and keys that no longer join values with `|`.
**The contract gains fields, the ruleset version becomes `pqcota-enrich/v5`, snapshots are compared by the v2
fingerprint, and the database gains one column.**

> **Upgrade every controller program first and run `pqcota-inventory -init-schema`. Only then upgrade `pqcota-jvmscan`
> and `collector.jar`.** Once a node has a stored snapshot with the new fields, programs of v0.28.0 and earlier can no
> longer read that node's history or the full view (see Rolling back). The new fields appear only in results from the
> new collectors, so until the collectors are upgraded the controller can still be rolled back.

### Upgrading

- **Order.**
  1. **All controller programs, together.** That is the whole `pqcota-ctl` bundle: on the inventory side
     `pqcota-ingest`, `pqcota-inventory`, `pqcota-prune`, `pqcota-cbom-ingest`, `pqcota-source-evidence` and the rest;
     on the provisioning side `pqcota-approve`, `pqcota-provision` and `pqcota-records`. Do not leave a program of an
     earlier version reading the same database.
  2. **`pqcota-inventory -init-schema`**, once, as the schema owner. It adds the column `content_hash_v2` to
     `pqcota_snapshots` and changes nothing else; the number of tables stays 17. Until the column exists, the query
     commands stop and ask for it.
  3. **The JVM collector: `pqcota-jvmscan` and `collector.jar`, together.** The other collectors report nothing new
     and can be upgraded in any order.
- **An earlier controller with results from the new collector.** The collection result message is unchanged; the new
  values are JSON attributes inside its CBOM. A v0.28.0 `pqcota-ingest` loads such a result and leaves the new values
  out. After the controller is upgraded, loading the same result again fills them, because the ruleset version differs.
  Both were tested.
- **Rolling back.** Earlier programs refuse a stored snapshot that has the new fields, naming the first one they do not
  know (`unknown field "providers"`). We tested the v0.28.0 programs on a database where one node had such a snapshot,
  next to a database without one:
  - `pqcota-inventory` (the full view), `-history`, `-snapshot` of that snapshot and a `-diff` that includes it stop
    with status 1. `-snapshot` of an older snapshot of the same node still works;
  - `pqcota-provision --dsn` with an action on that node prints the playbook, then stops with status 1 while reading
    the history, and records nothing. Without `--dsn` it generates the playbook as before;
  - `pqcota-prune` stops with status 1, also when it only shows a plan;
  - `pqcota-approve --dsn` and `pqcota-records` worked with the plan we used. `pqcota-approve` reads stored snapshots
    only for an action based only on source evidence, or with a guide; that case was not tried;
  - `pqcota-ingest` still loads into that node. Once its snapshot is the newest, the full view and
    `pqcota-provision --dsn` work again. `-history`, `pqcota-prune` and a `-diff` that includes the new snapshot stay
    refused for as long as that snapshot is kept.

  On the control database, every one of these commands worked.
- **What the first loads after the upgrade show.**
  - **After the controller is upgraded**, the first load of each node stores a new snapshot even when nothing changed.
    Snapshots are now compared by the v2 fingerprint, and snapshots stored before have no v2 value; the ruleset version
    also differs. The new snapshot has the same assets, so `-diff` against the previous one shows no asset changes.
    From the second load on, identical results fold into one snapshot as before.
  - **After the collector is upgraded**, every JCA finding shows as `changed` once in `-diff`: the JDK and provider
    versions are now observed. Their asset IDs stay the same.
  - **JVMs in one deployment may be counted as more variants.** A variant now also separates the JDK and every
    provider's version, class and services. Two JVMs with the same provider names, one read by attaching and one by the
    static fallback, were one variant and are now two, because only the attached one has versions.
- **Finding IDs.**
  - **They stay the same** for every finding whose node ID, name, runtime, fork and path contain no `|`, and for JCA
    findings whose result names the kind of application key, whose ID already had a form without separators.
  - **A finding that has `|` in one of those parts gets a new ID**, in a new form (`pqcota-finding-id/v2`). Before, two
    different findings could get the same ID that way. Such a finding shows once as removed and added in `-diff`. A plan
    that names its old ID no longer finds it, so plan it again.
- **The v1 content fingerprint is unchanged.** It is still computed and stored for every snapshot. The CBOM property
  `pqcota:snapshot.content_fingerprint` is still v1; `pqcota:snapshot.content_fingerprint_v2` is added.
- **Snapshot references in plans.** A content reference may now name `pqcota-snapshot-content/v2` as well as v1.
  - A v2 reference finds only snapshots stored from v0.29.0 on, because earlier ones keep no v2 value.
  - v1 covers less than v2, so after the upgrade one v1 value can match two snapshots of a node with different content.
    `pqcota-provision --dsn` then **does not resolve** that reference: it names the snapshots on stderr, and the exit
    status is 3, as for any unresolved reference. Before, it took the newest of them, which could be the other state.
    Refer to such a snapshot by v2 or by its id.
  - A v1 reference that matches several snapshots with the same content, such as the snapshot the first load after the
    upgrade adds next to an older one, is not ambiguous and resolves to the newest, as before.
- **Migration tools that restore history** should pass each snapshot's stored v2 fingerprint in the new
  `RestoreInput.ContentHashV2`, read from the kept copy with `StoredFingerprints`. A tool written for v0.28.0 that
  leaves it empty still restores; those snapshots are kept without v2, and the next load of each content adds one
  snapshot, as after the upgrade.
- **Go toolchain.** The published programs are built with Go 1.26.12, as in v0.28.0.

### Built

- **The JVM collector reports the JDK from two sources.**
  - The attached agent reports the running JVM's `java.vendor`, `java.vendor.version`, `java.version` and
    `java.runtime.version`. The static fallback cannot, so it has none.
  - The collector also reads `<JAVA_HOME>/release`, through the target process's own root (`/proc/<pid>/root`).
  - **When the two versions differ**, the variant lists the fields in `jdkMismatch`, and the result's note gives both
    values and says the JDK at that path may have been replaced after the JVM started. The cause is not decided. The
    vendor strings are not compared: on Temurin 8 the running JVM says `Temurin` and the release file
    `Eclipse Adoptium`.
- **Each provider's version.** The agent reports every provider in chain order with its name, version, class, whether
  its services were seen, and its PQC services. It also says how the version was read: `getVersionStr()` (`str`, Java 9
  and later) or `getVersion()` (`double`, Java 8). The static fallback reports the names from `java.security`, without versions.
  The JVM collector's version is now `0.2.0`.
- **Contract.** `JcaInstance` gains `jdk_runtime`, `jdk_release`, `jdk_mismatch` and `providers`. `JcaAxes` gains
  `providers` and `providers_summary`. The new messages are `JdkIdentity` and `JcaProvider`, and the new enum is
  `JcaVersionMethod`. Normalization refuses a result that contradicts itself: providers on a variant whose chain was
  not observed, provider names that differ from the observed chain, a `jdkMismatch` that the two sources do not give,
  an unknown way of reading a version, or PQC services on a provider whose services were not seen.
- **A finding shows a value only when every variant has it, and it is the same.**
  - This holds for `jdk_vendor` and `jdk_version` separately, and for the provider chain with all its fields.
  - Otherwise the finding says why, in this order, joined by `; `: `varies (N variants)`,
    `sources disagree in M of N variants`, `not observed in U of N variants`. A known value is not written as the
    finding's value when another variant is unknown. The value of each variant is in its instance.
  - When no variant has the value, it is empty, as for results from earlier collectors.
  - The existing fields `provider_set`, `pqc_readiness` and `fips_validation` keep their rules. So when variants
    differ only in a provider's version, `provider_set` has the chain and `providers` is empty.

  | Variants | `jdk_version` |
  |---|---|
  | two JVMs, one attached (21.0.13), the other's JDK unknown | `not observed in 1 of 2 variants` |
  | one JVM, the running JVM says 21.0.13 and the release file 21.0.99 | `sources disagree in 1 of 1 variants` |
  | JDK 21.0.13 and 21.0.11 | `varies (2 variants)` |
  | Temurin 8 | `1.8.0_492`, vendor `Temurin (release file: Eclipse Adoptium)` |

- **Views and exports.** The JCA line of the inventory view and of `-diff` shows `jdk=`, `vendor=` and
  `provider_versions=`, and `-snapshot` shows each variant's JDK. A CycloneDX export adds `pqcota:jca.providers` (JSON),
  `pqcota:jca.providers_summary`, and for each variant with the new fields `pqcota:jca.instance.detail` (JSON).
- **The v2 content fingerprint** (`pqcota-snapshot-content/v2`, `history.ContentHashV2`). Every field carries its
  length, so a value containing a separator cannot be mistaken for two values. It covers what v1 covers, plus the new
  JCA fields. Records are ordered by comparing their fields one by one. Snapshots of the same content give the same
  value whatever the input order, and different content gives different bytes. It is stored in `content_hash_v2` and
  looked up with `ByContentHashV2`; rows stored before keep it empty.
- **Keys no longer joined with `|`.**
  - Normalization merges records by a key with one field per value, and `-diff` matches records by the same key. Two
    records whose values joined with `|` gave the same string were merged before; they are now kept apart.
  - The old content hash orders its records in a fixed way, so it no longer depends on the input order.
  - The DOT graph of `pqcota-discover-view` draws each line once by the same kind of key.
- **Restoring history with two fingerprints.** A restore now carries each snapshot's stored v2 fingerprint, checks it
  against the content when it is given, and writes it as given, empty for a snapshot stored before v0.29.0. It refuses
  a snapshot as a duplicate only where the original store would have folded it: by v2 when the record has a v2 value, by
  v1 when it does not. So two snapshots with the same v1 and different v2 are each restored, and so are a snapshot from
  before the upgrade and the same content stored by the first load after it.
- **Tests.**
  - The JDK and provider rules: the summaries in the table above, every value that separates variants, each self-
    contradiction normalization refuses, the two ways of reading a version, the `-diff` of two snapshots that differ only
    in a provider version (same ID, `changed`), and the export properties.
  - The fingerprint and keys: values containing `|` kept apart, v2 independent of the order, a database written by
    v0.28.0 opened and loaded by v0.29.0 (the column is added, old rows keep it empty, the first load stores one
    snapshot and the second folds into it).
  - Restoring and references, with the in-memory store and PostgreSQL: two snapshots with the same v1 and different v2
    restored separately, with later loads folding as on the original; a history across the upgrade restored with the
    old row's v2 left empty; a duplicate by v2, a duplicate by v1 for a row without v2, and a wrong v2 each refused
    without writing anything; an ambiguous v1 reference left unresolved with both snapshots named; v2 references
    resolving each snapshot; a v1 reference to one content in two rows resolving to the newest; and a v2 reference to a
    snapshot from before v0.29.0 not found, with the reason.
  - Running JVMs: 14 JDK images (Temurin 8, 11, 17 and 21, Corretto, Zulu, Liberica, Debian, Semeru, Red Hat UBI and
    SapMachine) were checked for how the release file and the running JVM report the JDK. The release files of the
    Java 8 images lack keys that the others have, and the vendor differs on Temurin 8. In the images we checked, the
    versions agreed wherever both had them; we do not assume this for others. With Java 8, 11, 17 and 21, a JVM read by
    the static fallback, a release file changed after start, two JDK versions, Bouncy Castle 1.79 next to 1.85, and
    attach next to the static fallback, the collector and the inventory gave the results in the table above.
  - Mixed versions: every combination of the new and v0.28.0 agent and `pqcota-jvmscan` produced a result. The v0.28.0
    programs were run against the new results and the stored snapshots, as described under Upgrading. A v0.29.0
    `pqcota-inventory` on a database that has not been upgraded stopped and asked for `-init-schema`.
  - Sixteen changes that each break one rule were checked against the tests. All were caught. Setting the ruleset version
    back to v4 is caught only by the mixed-version test: the upgraded controller then reused the earlier observation,
    and the versions stayed empty.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.29.0` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.29.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.29.0, the pqcota-discovery tag commit and `dirty=false`;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.29.0` and
    the tag commit `07f8fe7`. For six representative files, a copy with one byte changed, the `v0.28.0` tag and the
    `v0.28.0` commit were each refused.
- **The released programs on running JVMs.** The JVM checks above were run again with the released
  `pqcota-jvmscan`, `pqcota-ingest`, `pqcota-inventory` and `collector.jar` (their SHA-256 matching the manifest): the
  eleven cases with Java 8, 11, 17 and 21, the static fallback, the changed release file, a JVM whose JDK is not known,
  two JDK versions, Bouncy Castle 1.79 next to 1.85, and attach next to the static fallback. The collected variants and
  the inventory lines are the same as with the programs built for testing. The released `pqcota-jvmscan`, run outside
  the container, reported the JDK version of the JVM inside it, 21.0.13, both with another release file at the same
  path on its side and with none.
- **The published modules with the restore and reference tests.** The `v0.29.0` modules of pqcota-inventory and
  pqcota-provisioning, downloaded through the Go module proxy and checked against the checksum database, passed their
  own tests of the `history` and `provisioning` packages with the in-memory store and PostgreSQL, including the restore
  and reference tests above (111 passed, none failed or skipped).

### Fixed

- **The JDK version of a JVM in a container was read from the scanner's file system.** *Which version it entered in:*
  it was there in v0.10.0, the first release of the separate repositories. *What came out wrong:* when
  `pqcota-jvmscan` ran outside the container, `-recon` showed the version of the JDK at the same path on the scanner's
  side, or none if there was none (reproduced with v0.28.0: `99.0.0-host` and empty, for a JVM running 21.0.13). The
  collection results did not carry this value before v0.29.0. The JDK release file is now always read through the
  target process's root, and the reproduction gives 21.0.13 in both cases.
- **The static fallback looked up `java.security` the same way.** If the same path existed on the scanner's side, it
  read the scanner's file first. It now always reads through the target process's root. This was found by reading the
  code and was not reproduced; see Not verified.

### Not verified

- **The static fallback in a container.** The `java.security` fix above is covered by a unit test of the path rule
  and by JVMs in the same container as the scanner, where the target's root is the scanner's root. Reading it from a
  JVM in another container was not run, before or after the fix.
- **Whether attaching is possible** (`attachCapable`) is still decided by looking for the attach library in the
  scanner's file system, the same kind of fault as the one fixed above. For a JVM in a container it can be judged by
  the scanner's JDK. It only chooses which way to try first, and a failed attach falls back to the next way. It is
  not changed in this release and was not tested.
- **`pqcota-approve` on a plan whose actions use source evidence or a guide**, during a rollback (see Upgrading).

### Compatibility

- Fields, messages and an enum are added to the contract; nothing is removed or renumbered.
- The ruleset version is `pqcota-enrich/v5`. Snapshots are folded by the v2 fingerprint; `history.ContentHashV1` and
  `ByContentHashV1` are unchanged.
- One column is added (`pqcota_snapshots.content_hash_v2`); no table is added, changed or removed.
- `history.RestoreInput` gains `ContentHashV2`. `history.SnapshotFingerprints` (`StoredFingerprints`) is added, and
  `history.SnapshotLookupV2` has `ByContentHashV2` and `SnapshotsByContentHashV1`; both stores implement them.
  `provisioning.ResolveReference` with a lookup that lacks `SnapshotLookupV2` leaves content references unresolved.
- Stored snapshots with the new fields cannot be read by v0.28.0 and earlier (see Rolling back).

---

## v0.28.0 — A node's history can be restored from a kept copy (2026-12-20)

**Goal** — a way to write a node's observation history back from a kept copy: when moving to a new database, or after
losing one ([pqcota#11](https://github.com/randyinthedev-hash/pqcota/issues/11)). A normal load cannot do this. It gives
each observation a new number and the time of the load, so the history would show the day it was moved, not the days
it was observed. This release adds a programming interface for a migration tool. **The contract, the ruleset version,
the content fingerprint rule and the signature are unchanged. The database gains two tables.**

> **Run `pqcota-inventory -init-schema` after upgrading.** Until the two new tables exist, the query commands stop and
> ask for it. With `PQCOTA_AUTO_DDL=0`, so do the writing commands.

### Upgrading

- **Schema.** Run `pqcota-inventory -init-schema` once, as the schema owner. It adds `pqcota_observation_restores` and
  `pqcota_restore_closures` and changes nothing else. Programs of v0.27.0 keep working on the upgraded database.
- **Upgrade every `pqcota-ingest` together.** The key of an observation made when a node goes back to earlier
  processing conditions (X, then Y, then X again) is now built from the previous observation's key, not its number.
  An ingest of v0.27.0 and one of v0.28.0 loading the same node would give the same switch different keys, and the
  second would make a second observation instead of returning the first. Keys already stored are not changed.
- **Collectors** did not change; upgrade them in any order.
- **Go toolchain.** The published programs are built with Go 1.26.12, as in v0.27.0.

### Built

- **`history.ObservationRestorer`** in `pkg/inventory/history`, for the in-memory store and PostgreSQL. A migration tool
  reads each observation from the kept copy and passes it in: its key, the original number, the time it was loaded,
  its source results (with the time each was first stored), its snapshot (with the time it was made) and its load
  attempts (with their times and signature checks). These are written as given. The observation gets a new number in
  the new database, and the restore is recorded beside it with the original number and the time of the restore.
- **What is checked, and what is not.** The copy must agree with itself: each source result's hash under its hash
  rule (a v1 result must also pass the v1 checks), the key of its set of results, the observation key, the snapshot's
  content fingerprint, the first attempt having made the observation and the rest having reused it, and the
  reprocessing mark. **This is a consistency check, not proof that the copy is genuine.** A copy whose results and
  hashes were changed together passes, and the signature checks in the load attempts are copied as recorded, not done
  again. Restore only a copy you trust. Writing needs the same database privilege as loading.
- **Order and repetition.** A node is restored in the order of the original numbers. Times are kept as received and
  are not used for the order, so observations with the same time are restored as given. Sending an observation that
  is already restored again writes nothing and says it is already present; the same key with other content is
  refused. So a restore that stopped halfway can be sent again from the start.
- **A node with normal loads is not restored into.** A node that already has observations from normal loads is
  refused. Once a normal load has been recorded on a restored node, whether it made a new observation or returned an
  existing one, no new observation is restored there; sending one that is already restored is still answered as
  already present.
- **Pruning.** An observation whose load time is at or before a pruning cut on that node is refused unless the
  migration tool allows it explicitly; one restored that way is marked, and the next pruning may remove it again.
  When pruning removes a restored observation, its observation, links, attempts and snapshot go as for any other, and
  the restore record stays as an audit trail; that observation cannot be restored again. If pruning removes the records
  of a normal load made after a restore, the node is first marked closed to restoring, so removing those records does
  not reopen it.
- **`-observations` and `-observation` mark restored observations**: when each was restored and its number in the
  original history, `older than a pruning cut` where that applies, and `recorded before the restore` on its load
  attempts.
- **Keys made after a restore cannot meet restored keys.** The key for going back to earlier processing conditions
  held the previous observation's number. A restore gives observations new numbers, so a key computed later could
  equal one stored in the restored history and return that old observation. It now holds the previous observation's
  key, which a restore keeps.
- **Tests.** With the in-memory store and PostgreSQL:
  - a history of two nodes (switching conditions back and forth, an older result sent again) restored into an empty
    store gives the same keys, times, source results, snapshots, reprocessing marks, attempts and current snapshot;
    the same holds with every time set to one value;
  - normal loads after the restore make the same decisions as on the original;
  - sending the restored observations again gives "already present" for each, and changed content is refused;
  - restoring is refused after a normal load that made an observation and after one that returned one, while another
    node can still be restored;
  - 17 kinds of bad input, wrong order or a node that cannot take a restore are refused and write nothing;
  - at, before and after a pruning cut, with and without the explicit allowance;
  - pruning a restored observation, and pruning the records of a normal load after a restore.

  Two checks were run against the code without the change. A history with number-based keys was restored into a store
  that numbers differently. With the old key, the fourth load after the restore returned a restored observation and
  the current snapshot stayed at the other conditions. With the step that closes a node removed, a new observation
  could be restored after pruning had removed the normal load's records. Both checks failed in both stores, as
  expected.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.28.0` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.28.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.28.0, the pqcota-discovery tag commit and `dirty=false`;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.28.0` and
    the tag commit `c29dedd`. For six representative files, a copy with one byte changed, the `v0.27.0` tag and the
    `v0.27.0` commit were each refused.
- **The released programs with the restore API.** A test program built from the `v0.28.0` tag modules called
  `RestoreObservation`; the released `pqcota-ingest`, `pqcota-inventory`, `pqcota-prune` and `pqcota-nodescan` (their
  SHA-256 matching the manifest) did the collection, the loads, the views and the pruning. Two nodes were collected next
  to nginx and HAProxy and loaded into PostgreSQL. Each of six databases was created with
  `pqcota-inventory -init-schema`, which made 17 tables including the two restore tables; every later command ran
  with `PQCOTA_AUTO_DDL=0`.
  - a history of four observations, one of them made by going back to earlier conditions, was restored into an empty
    database: keys, times, source results, snapshots, attempts and the current snapshot are the same as the original,
    sending it again gave "already present" for each, and `-observations` and `-observation` show the restore marks;
  - the same three loads on the original and on the restored database made the same decisions and the same keys,
    including a new key for going back to earlier conditions;
  - four restores of the same history at once wrote each observation once and gave "already present" for the rest;
  - against a pruning cut, observations loaded before it and at it were refused without the explicit allowance and
    wrote nothing; with it they were restored and marked as older than the cut, and sending them again gave "already
    present". An observation after the cut was restored without the allowance;
  - after a normal load that returned a restored observation, restoring was refused; pruning that load's records kept
    the restore records, marked as pruned, and closed the node, and restoring stayed refused. After a normal load that
    made a new observation, restoring was refused before and after pruning, and pruned observations were refused when
    sent again. No refusal wrote any rows.

### Fixed

- **The command reference did not say that a malformed asset scope policy stops with status 2** (since v0.27.0, which
  added the check). It now says so, in English and Korean: the load stops before the store is opened, names the row
  and the column, and stores nothing. The program already behaved that way.

### Compatibility

- Two tables are added (17 in all for `-init-schema`); no table or column is changed or removed.
- The keys of observations made by going back to earlier conditions differ between v0.27.0 and v0.28.0 (see Upgrading).
  `history.ReturnObservationKey` stays, for checking keys stored by v0.27.0; new keys use
  `history.ReturnObservationKeyV2`.
- `history.Observation` gains `RestoredAt`, `OriginalSeq` and `RestoredBeforeRetention`.

---

## v0.27.0 — Asset scope rules can name a node (2026-12-19)

**Goal** — an asset scope rule applied to every node. Removing one asset from management on one server (for example
the `libcrypto` of an operating system package) removed it on every node that used the same library
([pqcota#10](https://github.com/randyinthedev-hash/pqcota/issues/10)). This release adds a `node` column, so a rule
can apply to one node. **The contract, the ruleset version, the content fingerprint rule, the signature and the
database schema are unchanged.**

> **Upgrade every `pqcota-ingest` that reads the policy file first. Only then deploy a policy with a `node` column.**
> An ingest of v0.26.1 or earlier drops the sixth column and applies the rule to **every node**: an `exclude` written
> for one node removes that asset from management everywhere, and the load summary only shows a larger excluded count.

### Upgrading

- **Order.** First upgrade every `pqcota-ingest` that is given the policy file with `-scope-assets`, on every host and
  in every scheduled job. Then write the `node` column into the policy and deploy it. An ingest that was missed does not
  refuse the new file: it reads five columns and applies each node rule to every node, without an error.
- **Check before you deploy the policy.** Run each `pqcota-ingest` with `--version` and see `v0.27.0` or later.
- **Existing policy files** without a `node` column are read and applied as before, and give the same processing
  conditions, so loading the same results again after the upgrade returns the existing observations (`reused`). The
  exception is a row with text after a fifth column, usually a note with an unquoted comma: it is now refused before
  anything is stored (see Compatibility).
- **Collectors** did not change in what they produce; upgrade them in any order. The database schema did not change.
- **Go toolchain.** The published programs are built with Go 1.26.12, as in v0.26.1.

### Built

- **A sixth column, `node`.** A rule with a node applies only to the snapshot of that node. The value is compared
  exactly with the snapshot's node ID (the results' `target_node_id`). It is not a pattern: only an empty cell means
  every node, and `*` is the literal node ID `*`. Rules without a node apply to every node, as before, and the last
  rule that matches still decides. So "managed everywhere, excluded on one node" and "excluded everywhere, kept on one
  node" are written with the order of the rules.
- **The `node` column is read only under the header `action,runtime,lib,app_key,note,node`.** A file with the
  five-column header, or with no header, has five columns.
- **A policy file that does not line up stops the load before anything is stored.** A header with other names or
  another order, or a value beyond the columns of the file, is refused with the row and the column. Nothing is
  written: no source result, observation or snapshot. A note that contains a comma must be in double quotes.
- **Changing a rule for one node reprocesses only that node.** The processing conditions recorded with an observation
  now hold only the rules that apply to its node. Adding, changing or removing a rule for one node leaves the other
  nodes' conditions as they were, so loading the same results again returns their existing observation (`reused`). A
  policy without a `node` column gives the same conditions as before, so loading the same results again after the
  upgrade returns the existing observations.
- **A rule that names a node not in the load is reported.** The summary prints
  `note: asset scope rule N names node "…", which is not in this load — it decided nothing here`. The exit status does
  not change, since loading only some nodes is normal.
- **Tests.** With the in-memory store and PostgreSQL: X → Y → X makes a new observation and the current snapshot follows
  X; loading X again reuses it; switching back and forth five times gives five distinct observations; concurrent loads
  of the same switch make one observation (with the node lock, and with the lock removed in a test); resending older
  results still leaves the current snapshot at the newer ones. Through `pqcota-ingest` on PostgreSQL: adding, changing
  and removing a rule for one node reprocessed only that node while the other node, to which no rule applied, returned
  its existing observation each time; five malformed policy files stopped with exit status 2 and left no source result,
  observation or snapshot. The processing conditions of a policy without a `node` column were compared with the values
  computed by the v0.26.1 source and are the same.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.27.0` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.27.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.27.0, the pqcota-discovery tag commit and `dirty=false`;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.27.0` and
    the tag commit `94bf24c`. For six representative files, a copy with one byte changed, the `v0.26.1` tag and the
    `v0.26.1` commit were each refused.
- **The released programs** (`pqcota-nodescan`, `pqcota-ingest` and `pqcota-inventory` of v0.27.0 and v0.26.1, their
  SHA-256 matching each release's manifest). Two nodes were collected next to nginx with the same two libraries, and
  loaded into PostgreSQL. The schema was created with `pqcota-inventory -init-schema`, and every load ran with
  `PQCOTA_AUTO_DDL=0`.
  - a rule for one node excluded a library on that node only, and an `include` after the `exclude` brought it back;
    changing the rule and removing it reprocessed that node only. The other node, to which no rule applied, returned
    its existing observation at every load (18 of 19 attempts reused, one observation);
  - X → Y → X made a new observation, and the current snapshot went back to the snapshot of the first X; loading X
    again, and four loads of X at once, made no new observation; four loads at once right after a switch to X made
    one observation. The observation and attempt counts matched at every step;
  - after newer results of one node, loading its older results again returned their observation and the current
    snapshot stayed at the newer ones;
  - a rule naming a node not in the load printed the `note:` line, with exit status 0;
  - the CycloneDX export of the current snapshot counted the excluded library and carried the note that exclusion is
    not absence, only on the node where it was excluded;
  - a five-column policy loaded by v0.26.1 and loaded again by v0.27.0, from the same file and from the same rules
    without a header, returned the existing observations;
  - a header with another name or order, a value beyond the columns (six-column header, five-column header, no
    header) and an unquoted comma in a note (with and without the header) each stopped with exit status 2 before the
    store was opened. No source result, observation, snapshot, attempt or refusal entry was written.

### Fixed

- **Going back to earlier processing conditions left the current snapshot at the later ones** (since v0.21.0, which
  introduced the reuse of observations). Loading the same results under conditions X, then Y, then X again returned
  the first X observation for the last load. No new observation was made, so the node's current snapshot, the
  inventory view, `-snapshot` and the CycloneDX export stayed at the result of Y while the policy file said X. The last load now makes a new
  observation, marked as a reprocessing, and the current snapshot follows X. Loading the same conditions again still
  returns that observation, and concurrent loads of the same switch make one observation. Resending older results after
  newer ones is unchanged: it returns the older results' observation and the current snapshot stays.
- **The command reference said that `include` beats `exclude`** (since v0.10.0, with the English command reference). The
  last rule that matches decides, as the code already did in v0.10.0; the reference now says so. No output was wrong,
  but a policy written from that sentence, with an `include` before an `exclude`, was decided by the later `exclude`.

### Compatibility

- A policy file with five columns and a note without a comma is read and applied as before.
- **A policy row with a value after the fifth column is now refused.** Earlier versions dropped it, so a note with an
  unquoted comma lost the text after the comma. Put such a note in double quotes. It is refused, not read as a node,
  so an existing policy does not change its reach without notice.
- `scope.AssetPolicy.Managed` and `Apply` in `pqcota-common` take the node ID as their first argument.

---

## v0.26.1 — A security fix for collector signatures (2026-12-19)

**Goal** — fix a security defect in the signatures that collectors put on their results. Details are in the security
advisory [GHSA-jh79-7whp-v36r](https://github.com/randyinthedev-hash/pqcota/security/advisories/GHSA-jh79-7whp-v36r). **The contract's fields, the ruleset version and the content fingerprint rule are
unchanged.** What changed: the form collectors sign, how `pqcota-ingest` checks signatures, the hash that identifies a
kept source result, and one column added to the refusal table.

**Upgrade `pqcota-ingest` first, then the collectors.** One release is five tags, as before. An earlier
`pqcota-ingest` refuses results signed by v0.26.1 collectors (see Upgrading).

### Security

- **A collector signature could stay valid on a changed result.** *Which version it entered in:* the signed form is
  the same since v0.1.0; the reproduced case needs the application key of observed connections, added in v0.3.0.
  *What came out wrong:* see the advisory. Collectors now sign a form in which every field carries its length, marked
  `ed25519-c2:`. `pqcota-ingest` still checks signatures in the old form (`ed25519:`),
  but only for results whose signed bytes can be read back in one way only; other old-form results are refused with the
  field named.

### Upgrading

- **Order.** Upgrade every `pqcota-ingest` that loads results, then the collectors on the nodes (`pqcota-netcap`,
  `pqcota-nodescan`, `pqcota-jvmscan`, `pqcota-cngscan`, `pqcota-declare`, `pqcota-declare-attribution`).
  `collector.jar` signs nothing and did not change.
- **What an earlier `pqcota-ingest` does with a new signature.** It does not know the `ed25519-c2:` form. With a key file
  or collector-bound keys it refuses the result as `no signature`. With `PQCOTA_VERIFY_KEY` as a plain key list, it
  refuses it as a signature mismatch. Without any key it does not check signatures, and loads the result as unverified.
- **Results already signed by earlier collectors keep loading**, unless a value in them is one the old form cannot carry
  unambiguously. Then the result is refused with the field named, for example
  `the v1 signed form of this result is ambiguous: envelope.machine.ips[0] is empty`, and has to be collected again with
  a v0.26.1 collector. The values are:
  - `>` in the node ID of a connection, or `@` in the node ID of its peer;
  - `/` in the address, group, cipher or application kind of a connection;
  - a line break, or a NUL character, in any field of a connection; a NUL character in the envelope, the format strings,
    the CBOM or the completeness note;
  - `|` or a NUL character in a machine identity field; `,` or an empty entry in its IP list;
  - a timestamp that is not valid, or exactly 1970-01-01T00:00:00Z.

  The released v0.26.0 collectors wrote none of these in our tests (see Built). A node ID given to a collector can still
  contain `>` or `@`. A `/` in a node ID is accepted, so `host://local` and path-like node IDs load as before.
  `pqcota-ingest -verify-keys` shows the form of each result (`v2`, `v1`, `no`) and the reason a result would be
  refused, without storing anything.
- **Source results are identified by a new hash.** New source results get `pqcota-result-canonical/v2`. Source results
  stored before keep their `pqcota-result-canonical/v1` hash and are not rewritten. When the same result is loaded
  again, it is linked to the row already kept, under that row's rule and hash, so loading the same results again still
  returns the existing observation. `pqcota-inventory -source-result` takes either rule.
- **A kept source result is reused only when it is the same result.** If a received result matches a kept row by hash,
  the stored copy and the received result are compared in the new form first. If they differ:
  - nothing is written for that node: none of its results in this load;
  - the other nodes are still loaded;
  - after the node's changes are rolled back, a refusal entry of kind `source-conflict` is kept with the new hash and its
    rule; if that entry cannot be written, standard error says so;
  - `pqcota-ingest` exits with status 1, and standard error names the node, the hash rule and hash, and when the stored
    copy was first kept.
- **Database.** The refusal table gets a `hash_rule` column. Refusal entries stored before get the v1 rule when they
  carry a hash, and an empty rule when they do not. With `PQCOTA_AUTO_DDL=0`, run `pqcota-inventory -init-schema` of
  v0.26.1 before loading; otherwise `pqcota-ingest` adds the column when it opens the store.
- **Do not go back to an earlier `pqcota-ingest` on the same database.** It looks up source results only by the v1 hash,
  so a result kept under the new hash would be kept a second time. This was read from the code, not tested.

### Built

- **Go toolchain.** The published programs are built with Go 1.26.12, as in v0.26.0.
- **Tests.**
  - Generated results, with and without separator characters in every field, empty IP entries, missing and empty
    envelopes, machine identities and completeness, and invalid timestamps: each old-form result that is accepted reads back to the same result,
    with records, IP addresses and layers compared after sorting. Of each pair of results that the tests list as ones
    the old form cannot tell apart, at least one is refused. The new form reads back to the same result for all of them.
  - For 600 generated results, the tests enumerated about 4.5 million alternative readings of the same old-form bytes
    and checked each; all were refused. This is a check over the generated samples, not over every possible input.
  - Results signed by the released v0.26.0 collectors with a test key were all accepted in the old form: `pqcota-netcap`
    on a server and a client, `pqcota-nodescan`, `pqcota-jvmscan` on three paths, `pqcota-declare`,
    `pqcota-declare-attribution`, and `pqcota-cngscan` on Windows 11.
  - Fixed values for both forms; a signature is checked only in the form its prefix names.
  - Loading after the upgrade returns the observation stored before it, against PostgreSQL and in memory. A node with an
    old-form result and a new-form result, loaded again in another order, with duplicates and by four loads at once,
    returns the same source results and observation.
  - A changed result with a kept hash, under either rule, is a `source-conflict`: the node is rolled back, the other
    node is loaded and the command exits with 1. The same when the refusal entry cannot be written.
  - Removing any of the checks above, or computing the observation key before linking to the kept row, makes these
    tests fail.

  Before tagging, the release candidate passed `make all` (the documentation and prose gates of the five repositories
  included), `go test` in the five repositories against PostgreSQL, and `govulncheck`.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.26.1` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.26.1 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.26.1, the pqcota-discovery tag commit and `dirty=false`;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.26.1` and
    the tag commit `c7f924c`. For six representative files, a copy with one byte changed, the `v0.26.0` tag and the
    `v0.26.0` commit were each refused;
  - the earlier `-cbom` checks passed again with the released programs.
- **The released programs** (`pqcota-netcap`, `pqcota-ingest` and `pqcota-inventory` of v0.26.0 and v0.26.1, their
  SHA-256 matching each release's manifest):
  - in one capture window, v0.26.0 `pqcota-netcap` signed in the old form and v0.26.1 in the new form, on both nodes;
  - the case described in the advisory was accepted by v0.26.0 `pqcota-ingest` with a key file, and refused by v0.26.1
    with the field named; the same change to a new-form result was refused as a signature mismatch;
  - v0.26.1 `pqcota-ingest` accepted the unchanged results of both versions; v0.26.0 refused the new-form results,
    with a key file as `no signature` and with `PQCOTA_VERIFY_KEY`;
  - against PostgreSQL, results loaded by v0.26.0 and loaded again by v0.26.1 returned the stored observations, with no
    new source result; a node with an old-form and a new-form result, also loaded by four `pqcota-ingest` at once, made
    one observation and was reused when loaded again; `-source-result` read the kept v1 row;
  - a result changed as in the advisory, loaded without a key so that its signature was not checked, matched the kept
    original by its v1 hash and was stopped as a `source-conflict`: exit 1, nothing written for that node, the other
    node processed, and a refusal entry with the new hash kept.

### Known limitations

- **Several `pqcota-ingest` started at once can fail with a deadlock when opening the store.** Each one applies the
  schema again in one transaction when it opens the store, and some tables are locked in an order that can deadlock
  between them: `could not open the store: ERROR: deadlock detected`. The run that fails writes nothing and exits with
  status 1; run it again. With `PQCOTA_AUTO_DDL=0` (and the schema created with `pqcota-inventory -init-schema`) it
  did not happen. Four at once against a database that already had the schema, ten times: v0.26.0 failed 12 of 40,
  v0.26.1 13 of 40, and none of 40 for either version with `PQCOTA_AUTO_DDL=0`. Releases before v0.26.0 were not
  checked.
- **Old-form signatures are still accepted** when they meet the conditions above. Refusing them all is planned for
  v0.27.0, as a setting.
- The other limitations of v0.26.0 are unchanged.

---

## v0.26.0 — The network collector keeps each negotiation result as its own record (2026-12-18)

**Goal** — within one capture window, `pqcota-netcap` kept one record per peer, port, protocol, role and application,
with the group and cipher of the first connection it saw. Connections in that window that negotiated something else
were only counted, so a negotiation result could disappear before anything was stored. This release keeps each result
as its own record, and stops writing values that were not negotiated. **The contract's fields, the ruleset version, the
content fingerprint rule, the signature and the database schema are unchanged.** What `observed_count` counts is
narrower: connections with the same negotiated group and cipher.

### Built

- **One record per negotiation result.** Within one window, connections to the same peer, port and protocol, in the
  same role and from the same application, are one record only if they negotiated the same group and the same cipher.
  A different group or a different cipher makes another record with its own `observed_count`. The connections are
  still counted as before: one per distinct connection tuple in the window, so the counts of a window's records add up
  to the connections the collector saw.
- **A connection whose negotiation was not seen is its own record.** When the capture did not see the ServerHello,
  the group and cipher stay empty, and the connection goes into a record whose group and cipher are empty. It is no
  longer counted in a record that has values, and it does not borrow them.
- **Conflicting values on one connection are not decided.** If one connection tuple shows two different non-empty
  groups, or two different non-empty ciphers, the collector does not pick one: both the group and the cipher of that
  connection are left empty and not filled again, the connection is still counted once, and standard error lists it
  with the values seen (`negotiation conflict`). The decision does not depend on the order of the messages or on
  retransmissions.
- **A HelloRetryRequest is not a negotiation result.** A HelloRetryRequest has the form of a ServerHello and names a
  group, but it only asks the client to try again with that group (RFC 8446, section 4.1.4). The parser now recognises it by its
  fixed `random` and takes neither its group nor its cipher. The values come from the ServerHello that follows. A
  connection that ended after a HelloRetryRequest has an empty group and cipher.
- The [network collector reference](https://github.com/randyinthedev-hash/pqcota-discovery/blob/main/cmd/README.md#pqcota-netcap)
  and the [data model](https://github.com/randyinthedev-hash/pqcota-common/blob/main/contracts/data-model.md) describe
  the rules.
- **Go toolchain.** The published programs are built with Go 1.26.12 and `golang.org/x/net` v0.64.0, as in v0.25.0.
- **Tests.**
  - Collector unit tests:
    - connections differing only in the group or only in the cipher, given in mixed and reversed order;
    - connections with the same result;
    - a connection without a ServerHello next to connections with values;
    - a TLS 1.2 ServerHello with a cipher and no group;
    - a HelloRetryRequest followed by a ServerHello, and one with no ServerHello after it;
    - conflicting groups and conflicting ciphers on one tuple, in every order of the messages and with repeated
      messages;
    - values that do not conflict;
    - values containing the key separator.
  - The parser recognises a HelloRetryRequest.
  - A copy of the v0.25.0 aggregation, given the same messages, gives the same records when every record has one
    result and nothing is missing or conflicting, and different records exactly in the cases listed under Compatibility.
  - Taking the group and cipher out of the record key, restoring the old way of filling values, or removing the
    HelloRetryRequest check each makes these tests fail.
  - With real TLS (nginx and `openssl s_client`), ten connections were opened in one 30-second window, and the v0.25.0
    collector and this one were run together on both nodes:
    - three results on one port, mixed in order: v0.25.0 kept one record of 6, this version three records of 2;
    - two TLS 1.2 connections: v0.25.0 left the cipher out, this version keeps it;
    - two connections with a HelloRetryRequest, confirmed in the client's message log;
    - on each node the counts add up to 10, with one application and no conflict.
  - Loading the v0.25.0 result and then this one for the same nodes made one change point per node. `-diff` showed the
    records that had been folded as added, the TLS 1.2 record without a cipher as removed and the remaining record as
    a count change (×6 → ×2). The exported documents have one `protocol` component per result and pass the official
    CycloneDX 1.6 schema.

  Before tagging, the release candidate passed `make all` (the documentation and prose gates of the five repositories
  included), `go test` in the five repositories against PostgreSQL, and `govulncheck`.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.26.0` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.26.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.26.0, the pqcota-discovery tag commit and `dirty=false`;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.26.0` and
    the tag commit `3a99907`. For six representative files, a copy with one byte changed, the `v0.25.0` tag and the
    `v0.25.0` commit were each refused;
  - the earlier `-cbom` checks passed again with the released programs.
- **The released collector, in one capture window** (`pqcota-netcap` of v0.26.0 and of v0.25.0, their SHA-256 matching
  each release's manifest, run together on both nodes):
  - nginx and `openssl s_client` opened ten connections. The client held 6 to the TLS 1.3 port, 2 to the TLS 1.2 port
    and 2 to the HelloRetryRequest port, counted with `netstat`;
  - on both nodes, v0.26.0 wrote three records of 2 for the three results on the first port, where v0.25.0 wrote one
    record of 6. It wrote the TLS 1.2 record with the cipher code `0xc02b` and no group, where v0.25.0 left the cipher
    out;
  - the HelloRetryRequest happened (two ClientHellos and two ServerHellos in the client's message log), and the record
    has the group and cipher of the final ServerHello (`X25519MLKEM768`, `TLS_AES_256_GCM_SHA384`);
  - per port, the counts of the records add up to the connections `netstat` showed; no conflict was reported.
- **The released ingest and inventory** (their SHA-256 matching the manifest) loaded the v0.25.0 result and then the
  v0.26.0 result for the same nodes:
  - one change point per node;
  - `-diff` showed the TLS 1.2 record without a cipher as removed, the two results v0.25.0 had folded and the TLS 1.2
    record with its cipher as added, and the remaining record as a count change (×6 → ×2);
  - `-cbom` wrote five `protocol` components per node, and both documents passed the official CycloneDX 1.6 schema with
    no duplicate `bom-ref` and no dependency pointing outside the document.
  - A conflict on one connection tuple, and a connection that ended after a HelloRetryRequest, were not produced with
    real TLS; they were checked in the unit tests only.

### Fixed

All three were in the network collector since its first release, v0.1.0.

- **A different negotiation result in the same window was lost.** Only the first connection's group and cipher were
  kept for the record; the others were added to its count.
- **TLS 1.2 records had no cipher.** The values of a connection were taken from a message only when it carried a group.
  A TLS 1.2 ServerHello has a cipher and no group, so the cipher was dropped and the record had neither.
- **A HelloRetryRequest was read as the negotiation.** Its requested group and its cipher were recorded as negotiated,
  also for a connection that ended without a ServerHello.

### Compatibility

- No change to the contract's fields, the ruleset version, the content fingerprint rule, the signature or the database
  schema. The inventory, `-diff` and the CycloneDX export already tell records apart by group and cipher, and are
  unchanged.
- `observed_count` counts connections with the same negotiated group and cipher, where before it counted all
  connections of the peer, port, role and application in the window.
- **After upgrading the collector, a node can get a change point that is not a change on the wire.** Given the same
  captured messages, this version writes the same records as v0.25.0 only when every record had one negotiation result
  and no connection was missing its ServerHello, had conflicting values or ended after a HelloRetryRequest. Otherwise:
  - a record that mixed results becomes one record per result; `-diff` shows the new records as added and the remaining
    one as a count change;
  - connections without a seen negotiation become a record with an empty group and cipher;
  - TLS 1.2 records get their cipher; `-diff` shows the record without a cipher as removed and the new one as added;
  - connections that ended after a HelloRetryRequest, or showed conflicting values, lose the values they were given.

  An upgrade observes new traffic, not the same messages. The traffic, the applications that could be identified and
  what the capture missed also differ between two windows. So the change point after an upgrade can mix the
  collector's change with real changes; read the `-diff` with that in mind.
- Results produced by earlier versions keep their records when loaded again; the inventory does not split them.

### Known limitations

- **TLS 1.2 records have a cipher code and no group.** The cipher is written as its code point, for example `0xc02b`
  for ECDHE-ECDSA-AES128-GCM-SHA256: the collector names only the three TLS 1.3 ciphers. The TLS 1.2 key exchange group
  is in the ServerKeyExchange message, which is not read, so the group is empty. The quantum-resistance posture is
  derived from the group, so these records are shown as not known, not as classical.
- **A connection that ended after a HelloRetryRequest was checked only in unit tests.** The real TLS test produced
  HelloRetryRequests that were followed by a ServerHello.
- **The records of one connection seen from both nodes are still not paired.**
- The other limitations of v0.25.0 are unchanged, except that a capture window no longer folds different negotiation
  results into one record.

---

## v0.25.0 — Several nodes can be exported in one run (2026-12-18)

**Goal** — v0.23.0 and v0.24.0 export one snapshot of one node per run. This release exports several targets in one
run, one document each, with a manifest that says which snapshot each document describes, and without ever leaving a
half-written directory where a finished one is expected. **The contract, the ruleset version, the content fingerprint
rule, the signature, the database schema and the documents themselves are unchanged.**

### Built

- **`pqcota-inventory -cbom <target> [-cbom <target> …] -out-dir <new directory>`** (Linux only). Each target is
  `<node>` (its current snapshot) or `<node>@<snapshot id>`, as before.
  - **`-cbom` is repeated, one target each.** A node ID can contain a comma, so targets are never split out of one
    value. One target with `-out <file>` works as before.
  - **One document per target, plus `manifest.json`.** Each document is byte for byte what `-out` would write for
    that target at the same moment. A file is named after its node, made safe for a file name, followed by 12
    characters of a hash of the target (for example `web-01-24af8593ab98.cdx.json`). Nodes whose names differ only in
    case, or in characters a file name cannot hold, still get different files, and names are checked for collisions,
    ignoring case, before anything is written.
  - **The manifest** lists each target in the order given: the node, how the snapshot was chosen (`current` or
    `named`), the snapshot ID and when it was stored, the file, its SHA-256, and the number of components and of
    communication records.
- **Each node's snapshot is from its own time.** Each target's snapshot is chosen once, when that target is read, and
  that same snapshot is used for its document and its manifest line; a load that arrives during the export does not
  change either. The nodes are not read in one transaction, so their snapshots can come from different moments. The
  manifest says so, and says that client and server records in different documents are not paired or added up.
- **An existing directory is never touched.** The destination must not exist. Every target is read and every document
  built first; if any target fails, nothing is written. The files are written and synced in a temporary directory
  `.pqcota-cbom-…` next to the destination, and then moved into place with a rename that fails if the destination
  exists (`renameat2` with `RENAME_NOREPLACE`). An ordinary rename would replace an empty directory that appeared in
  the meantime; this one does not. If the destination appeared, or the file system cannot do such a rename, nothing is
  written and the status is 1; there is no fallback to an ordinary rename. Before the move, a failure removes only
  this run's temporary directory. The temporary directory of a run that was killed before the move is left as it is,
  since another run may own it.
- **After the move, the output is kept.** Once the directory is in place it is complete. If syncing its parent
  directory then fails, the directory is kept, the status is 1, standard error says that the output is complete but
  that its durability on disk could not be confirmed, and no success lines are printed. A run killed right after the
  move leaves a complete directory with no success lines, so success is judged by the status.
- **Argument errors** stop with status 2 before connecting: several targets with `-out`, `-out` together with
  `-out-dir`, the same target twice, a directory ending in `.` or `..`, and `-out-dir` on a system other than Linux,
  where a rename that never replaces is not available. The release bundles that contain `pqcota-inventory` are
  Linux bundles. The directory is created `0700` and the files `0600`.
- The rules are in the [inventory command reference](https://github.com/randyinthedev-hash/pqcota-inventory/blob/main/cmd/README.md#pqcota-inventory).
- **Go toolchain.** The published programs are built with Go 1.26.12 and `golang.org/x/net` v0.64.0, as in v0.24.0.
  `golang.org/x/sys` is now a direct dependency of `pqcota-inventory`, at the same version as before (v0.50.0).
- **Tests.** Two nodes; one node as both current and named; a missing node, a missing snapshot and a snapshot of
  another node (nothing written, no temporary directory); an empty directory, a file and a dangling link in place of
  the destination (left as they are); documents equal to `-out` byte for byte; file names for nodes that become equal
  when made safe or differ only in case, `.`, `..`, an empty name, long names and reserved names; a forced name
  collision (nothing written); a directory, a directory with a file, or a file appearing just before the move (left
  as it is, the temporary directory removed); eight writers to one destination at once, twenty times (exactly one
  succeeds each time); a file system without the non-replacing rename; argument errors; node IDs with a comma or a
  space; a failing sync after the move (output kept, status 1, no success lines); a process killed right after and
  right before the move, in a child process; a load arriving between choosing a snapshot and writing (each target's
  snapshot read once, document and manifest agree); and a failure before the move next to another run's temporary
  directory (left as it is). Replacing the non-replacing rename with an ordinary one makes the test of an empty
  directory appearing just before the move fail.

  Before tagging, the release candidate passed `make all` (the documentation and prose gates of the five repositories
  included), `go test` in the five repositories against PostgreSQL, and `govulncheck`.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.25.0` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.25.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.25.0, the pqcota-discovery tag commit and `dirty=false`;
  - all 54 files (8 assets and the 46 programs inside them) passed attestation verification against the repository,
    the release workflow, `refs/tags/v0.25.0` and the tag commit `2178aa1`. For six representative files, a copy with
    one byte changed, the `v0.24.0` tag and the `v0.24.0` commit were each refused;
  - the earlier `-cbom` checks (libraries, omitted versions, CNG, a named snapshot, refusals and argument errors)
    passed again with the released programs.
- **Several targets exported with the released programs** (`pqcota-nodescan`, `pqcota-ingest` and `pqcota-inventory`
  from `pqcota-ctl-linux-amd64`, their SHA-256 matching the manifest), against PostgreSQL 16, from four real
  `pqcota-nodescan` results collected next to nginx and next to haproxy:
  - one run with four targets: a node's current snapshot, the same node's earlier snapshot by name, a second node, and
    a node whose ID contains a comma. The manifest lists them in the order given; for each, its snapshot ID is the
    one in the document and the one a single `-out` export of that target gives, and its SHA-256, component count and
    record count match the file. Each document differs from the single `-out` document only in the export time. The
    directory holds the four documents and the manifest only, `0700` and `0600`, with no temporary directory left;
  - all four documents passed the official CycloneDX 1.6 schema, with no duplicate `bom-ref` and no dependency
    pointing outside the document;
  - two processes started together in one container, writing to the same new directory, twenty times: each time
    exactly one finished with status 0 and the other with status 1, and one complete set was left. Every time the
    other process got past the existence check and was stopped at the move ("appeared while writing");
  - an empty directory, a directory with a file, or a file in place of the destination gave status 1 and was left as
    it was; a missing node or another node's snapshot among the targets gave status 1 and left nothing; four argument
    errors gave status 2 without reaching the database.
  - A failing sync after the move, a process killed right before or right after the move, a file system without the
    non-replacing rename and a forced file name collision were checked only in the tests, by injecting the failure;
    the released programs have no way to switch that injection on.

### Compatibility

- No change to the contract, the ruleset version, the content fingerprint rule, the signature or the database schema.
- `-cbom <target> -out <file>` is unchanged, and a document is the same as v0.24.0 writes for the same snapshot.
- `-cbom` can now be given more than once. Given more than once with `-out` it stops with status 2.

### Known limitations

- **`-out-dir` works only on Linux.** Elsewhere, export one target at a time with `-out`.
- **The records of one connection seen from both nodes are still not paired,** in the documents or in the manifest.
- **A temporary directory left by a killed run is not cleaned up automatically.** Its name starts with
  `.pqcota-cbom-`.
- **Within one capture window, `pqcota-netcap` keeps one record per peer, port, protocol, role and application,** with
  the first negotiated group and cipher it saw. Connections in that window that negotiated a different group or cipher
  are counted in that record, not recorded separately. This is how the collector has worked; the export keeps every
  record it is given.
- The other limitations of v0.24.0 are unchanged, except that several nodes can now be exported in one run.

---

## v0.24.0 — Exported CycloneDX documents carry the observed communication records (2026-12-18)

**Goal** — the `-cbom` export of v0.23.0 counted a node's observed communication edges but left them out. This
release puts each of them into the document as what it is: one node's record of a connection, with the negotiated
algorithm, and without turning it into a count of connections. **The contract, the ruleset version, the content
fingerprint rule, the signature and the database schema are unchanged.**

### Built

- **Each observed communication record is a `protocol` asset.** `pqcota-inventory -cbom` now writes every edge stored
  in the snapshot as a `cryptographic-asset` component with `assetType: protocol`:
  - `protocolProperties.type` is `tls`, `ssh`, `other` for QUIC (the protocol is kept as a property) or `unknown`;
    the cipher, when recorded, is the cipher suite;
  - the negotiated group and the quantum-resistance grade derived from it are `pqcota:` properties only, like the
    other verdicts. CycloneDX 1.6 has no field for a negotiated group, and the grade is a judgement, not an
    observation;
  - the role (client, server or unconfirmed), the peer node or address, the port, the detection method, the count and
    the first and last time it was seen are `pqcota:` properties;
  - its `bom-ref` is a hash of all the fields the inventory uses to tell two records apart (the observing node, peer,
    address, port, protocol, role, detection method, negotiated group, cipher, app key and app key kind), serialized
    with their boundaries kept. Two records that differ only in the group or the cipher stay two components.
- **Application relations come only from the record.** When the collector found which application held the socket,
  that application's component (the same one that `dependsOn` its libraries) `dependsOn` the record. A record whose
  application was not identified gets no application, and says that it was not identified, which does not mean there
  is none. No relation is made between a record and a library: an app key shared with a library does not show that the
  connection used it.
- **What is not recorded is left out, not guessed.** The role and the port are kept as stored, each on its own: a
  record from an older version can have a port and no role, and keeps its port. A port of 0, a missing cipher or group,
  missing times and a zero count are left out. The protocol version is not observed and is never set.
- **Client and server records are not added up.** The document holds this node's records only, and the observing
  node is always this node. When both nodes observe one connection, each node's document has its own record; adding
  client and server records does not count connections. One connection pattern can also be several records when the
  application was identified for some connections and not others. `metadata` gives the number of records with this
  note, and the command's summary says "connection records (this node's own; not a count of connections)".
- The rules are in the [inventory command reference](https://github.com/randyinthedev-hash/pqcota-inventory/blob/main/cmd/README.md#pqcota-inventory).
- **Continuous integration builds the release bundles for arm64.** The `ci` workflow of `pqcota` now has a
  `cross-build` job for `amd64` and `arm64` that builds the two Linux bundles of the release (the node collectors and
  the controller programs) statically, as the release workflow does. Before, arm64 was first built by the release
  workflow after tagging. These are the two `cross-build` checks that `main` requires.
- **Go toolchain.** The published programs are built with Go 1.26.12 and `golang.org/x/net` v0.64.0, as in v0.23.0.
  `govulncheck` found no vulnerabilities in the five repositories.
- **Tests.** Records for TLS (client, with a group, cipher, times and an application), SSH (server, the peer an
  address only), QUIC, an unknown protocol and role, and a record with a port and no role; that records differing only
  in the group, the cipher, the detection method or the app key kind, or in where a `|` falls, all stay, with unique
  hashed `bom-ref`s, whatever the input order; that two stored records with one identity are merged as the inventory
  merges them; that the grade stays a property; and that only the application that held the socket relates to a
  record. Removing the cipher from the `bom-ref` makes the test fail. Generated documents, one of them with five
  records, passed the official CycloneDX 1.6 schema with no duplicate `bom-ref` and no dependency pointing outside
  the document.

  Before tagging, the release candidate passed `make all` (the documentation and prose gates of the five repositories
  included), `go test` in the five repositories against PostgreSQL, and `govulncheck`.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.24.0` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.24.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.24.0, the pqcota-discovery tag commit and `dirty=false`;
  - all 54 files (8 assets and the 46 programs inside them) passed attestation verification against the repository,
    the release workflow, `refs/tags/v0.24.0` and the tag commit `b0f11b8`. For six representative files, a copy with
    one byte changed, the `v0.23.0` tag and the `v0.23.0` commit were each refused;
  - the `-cbom` checks of v0.23.0 (libraries, omitted versions, CNG, a named snapshot, refusals and argument errors)
    passed again with the released programs.
- **Communication records from a real capture, exported with the released programs** (`pqcota-netcap`,
  `pqcota-nodescan`, `pqcota-ingest` and `pqcota-inventory` from `pqcota-ctl-linux-amd64`, their SHA-256 matching the
  manifest), against PostgreSQL 16. Two containers ran `pqcota-netcap` at the same time while one opened TLS 1.3
  connections to nginx on the other. The capture was split into three windows, because within one window netcap
  keeps one record per peer, port, role and application, with the first group and cipher it saw. The second
  window changed only the cipher and the third only the group:
  - each node's document has one `protocol` asset for each stored record (four on each side), with the role, peer,
    port, protocol, group, cipher, count and application of the stored source result, and no other;
  - the client's records and the server's records of the same connections stay in their own documents; nothing pairs
    or adds them;
  - records that differ only in the cipher, or only in the group, are separate assets on both sides. The
    `X25519MLKEM768` records carry the grade `pqc-hybrid` as a property;
  - nginx (`/usr/sbin/nginx`) held the server's sockets on port 4433, and only nginx `dependsOn` those records. The
    server's record on port 4434 has no application: the nginx worker there ran as another user, so netcap could not
    read its process. That record says the application was not identified, and nothing points to it. No library
    relates to a record;
  - both documents passed the official CycloneDX 1.6 schema, with no duplicate `bom-ref` and no dependency pointing
    outside the document.

### Fixed

- **The demo's expected output showed four records where a run shows more.** From v0.18.0 a node also records the
  connections it accepted, so the discovery view lists a client and a server record for each connection; the sample
  in `demo/expected-output` and the excerpt in the PQC migration primer still showed only the client side. The sample
  is now the output of a v0.23.0 run, with its whole console log next to it. It says that the number of records (10
  in that run) and the number not attributed to an application (`@?`) are what that run saw, not values to expect,
  and why one connection can be two records. The primer shows one client and one server record of the same connection
  and says not to add them up. Nothing the programs printed was wrong.
- **The release notes link on the site's landing page pointed at `main`**, while the documentation pages link to the
  release they were built from. It now points at the release too. From the next deployment of the site, which uses
  this release, the link follows the release.

### Compatibility

- No change to the contract, the ruleset version, the content fingerprint rule, the signature or the database schema.
- A document exported by v0.24.0 has more components than one exported by v0.23.0 from the same snapshot (one per
  record, and an application for each app key found only on records). `pqcota:edges_not_exported` is replaced by
  `pqcota:edges_exported`. A tool that reads only libraries and algorithms is not affected: the new components are
  `protocol` assets.

### Known limitations

- **One node and one snapshot per run.** Exporting several nodes at once is planned for the next release.
- **The records of one connection seen from both nodes are not paired.** Each node's document has its own; which
  records describe the same connection is not stated.
- **The protocol version is not recorded,** so it is never in the document.
- The other limitations of v0.23.0 are unchanged, except that communication edges are now exported.

---

## v0.23.0 — A stored snapshot can be exported as CycloneDX (2026-12-17)

**Goal** — hand what pqcota observed on a node to tools outside pqcota as a standard CycloneDX 1.6 document, built
from one stored snapshot chosen by name, without adding anything that was not observed. v0.22.0 let the received
source results be written out as they were; this release builds a new document from the inventory. **The contract,
the ruleset version, the content fingerprint rule, the signature and the database schema are unchanged.**

### Built

- **`pqcota-inventory -cbom <node>[@<snapshot id>] -out <file>`** writes one stored snapshot as a CycloneDX 1.6
  document. The node alone means its current snapshot; `<node>@<snapshot id>` means that snapshot. How it was chosen
  is recorded in the document. One document is one snapshot of one node: snapshots of different nodes were stored at
  different times, and a document has one timestamp.
- **What goes in:**
  - each OpenSSL, JCA or CNG finding as a `library` component. Its version only if it was observed; an OpenSSL path
    also as `evidence.occurrences`;
  - each app key on a finding as an `application` component that `dependsOn` that library. It stands for the app key,
    not a process, and the document says so;
  - each algorithm the CNG listed as a `cryptographic-asset` component under its CNG name, one per library that
    listed it, which that library `provides`. `primitive` is set only when the CNG class settles it; `cipher` and
    `rng` are left without one, and the class is kept as a property;
  - verdicts (readiness, FIPS, remediation), detection method and evidence strength as `pqcota:` properties only;
  - in `metadata`: the node, snapshot id, when the snapshot was stored, ruleset, content fingerprint, completeness,
    the count of assets excluded by scope, and each observation of this snapshot with its source results and their
    original observation times. `metadata.timestamp` is the export time.
- **Only relations a collector observed are made.** No algorithm-use relation comes from matching app keys. The
  algorithms of OpenSSL and JCA are not exported, because the inventory does not keep them per library.
- **What is not exported is counted:** observed communication edges, and findings whose runtime was not identified
  (they keep no component name; their source result can be written out with `-source-result`).
- The document is checked with the same check as a received CBOM before it is written, and only a new file is
  written. A missing node or snapshot, a snapshot of another node, or an existing file gives status 1 and no file; a
  malformed target, a missing `-out`, `-part`, or another query option alongside gives status 2 before connecting.
- The rules are in the [inventory command reference](https://github.com/randyinthedev-hash/pqcota-inventory/blob/main/cmd/README.md#pqcota-inventory).
- **Go toolchain.** The published programs are built with Go 1.26.12 and `golang.org/x/net` v0.64.0, as in v0.22.0.
  `govulncheck` found no vulnerabilities in the five repositories.
- **Tests.** The generator is tested on its own and the command on the in-memory store and on PostgreSQL:
  - an OpenSSL library with and without a version and path, a JCA chain, a CNG library and its algorithms;
  - a library shared by two applications, each of which `dependsOn` it, and no application for a library without an
    app key;
  - CNG `rng` is not exported as `drbg`; the same algorithm name reported by two CNG findings with different classes
    and providers stays two components, each provided by its own library, whatever the input order. An algorithm's
    `bom-ref` is a hash of the finding, name, class and provider list, so names such as `A` and `A#2`, or one provider
    named `P1,P2` and two named `P1` and `P2`, never share one;
  - edges and unnamed findings are counted and not listed; verdicts stay properties; times are kept apart; an
    observation loaded before v0.21.0 says it has no source record;
  - the same input gives the same bytes; every `bom-ref` is unique and every dependency points inside the document;
  - the current and a named snapshot, a snapshot of another node, a missing node or snapshot, an existing file and
    argument errors; PostgreSQL and the in-memory store give the same document apart from times.

  Generated documents (OpenSSL, JCA, CNG, an empty snapshot, a mixed one, and a real `pqcota-nodescan` result
  collected next to nginx) passed the official CycloneDX 1.6 JSON schema (`bom-1.6.schema.json` with its `spdx` and
  `jsf` references, from the CycloneDX specification repository at the `1.6` commit), with no duplicate `bom-ref` and
  no dependency pointing outside the document. The schema does not check those two; the tests do.

  Before tagging, the release candidate passed `make all` (the documentation and prose gates of the five repositories
  included), `go test` in the five repositories against PostgreSQL, and `govulncheck`. The Java sidecar
  (`collector.jar`) was not built in that check, because the container had no `javac`; the release workflow built
  it, and the published JAR passed the checks below.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - the manifest names the five `v0.23.0` tag commits;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.23.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - rebuilding the tag with the workflow's flags gave the same bytes for all 46 programs;
  - `collector.jar` carries v0.23.0, the pqcota-discovery tag commit and `dirty=false`; the release workflow built it;
  - all 54 files (8 assets and the 46 programs inside them) passed attestation verification against the repository,
    the release workflow, `refs/tags/v0.23.0` and the tag commit `876e59d`. For six representative files, a copy with
    one byte changed, the `v0.22.0` tag and the `v0.22.0` commit were each refused.
- **`-cbom` with the released programs** (`pqcota-inventory`, `pqcota-ingest` and `pqcota-nodescan` from
  `pqcota-ctl-linux-amd64`, their SHA-256 matching the manifest), against PostgreSQL 16:
  - two real `pqcota-nodescan` results for one node, collected next to nginx and next to haproxy. The node alone
    exported the second snapshot as `current`, with only the second result's hash. `<node>@<first snapshot>` exported
    the first as `named`, with only the first result's hash and the same components as when it was current;
  - the collector left the version of `libssl.so.3` empty, and the document has no version for it; `libcrypto.so.3`
    keeps `3.5.8`. Each application `dependsOn` both libraries;
  - CNG input loaded with the released `pqcota-ingest`: a real Windows 11 enumeration of 50 algorithms gave no
    `primitive` for its three `rng` and nine `cipher` entries, and no `drbg` anywhere. `A`, `A`, `A#2` and two `B`
    with different providers gave five algorithm components with five different `bom-ref`s, each provided by the CNG
    library, and the same components when loaded in reverse order;
  - all six documents passed the official CycloneDX 1.6 schema, with no duplicate `bom-ref` and no dependency pointing
    outside the document;
  - a missing node, a missing snapshot, a snapshot of another node and an existing file gave status 1 and left no file
    (the existing file unchanged); six argument errors gave status 2 without reaching the database.
- **Demo image** (`demo/Dockerfile`, checked after publishing): built from the five `v0.23.0` tags, and the demo ran
  from start to end (`up.sh`, `demo.sh`, `down.sh`, all status 0): discovery, inventory, and provisioning with generate,
  apply and roll back. The controller built the repositories with go1.26.12.

### Fixed

- **The inventory command reference did not say that `-source-result` argument errors exit with status 2.** The
  release notes of v0.22.0 did, and the released program behaved so. The reference now says it, in English and
  Korean. This was there from v0.22.0.

### Compatibility

- No change to the contract, the ruleset version, the content fingerprint rule, the signature or the database schema.
- `pqcota-inventory` refuses `-cbom` next to its other query options. `-out` now also goes with `-cbom`; `-part`
  still goes only with `-source-result`.

### Known limitations

- **One node and one snapshot per run.** There is no option to export several nodes at once.
- **Communication edges are not exported,** and neither are source-evidence locations.
- **Algorithms are exported only for CNG.** For OpenSSL and JCA the inventory keeps no algorithm list per library.
- **An application component is an app key.** Several processes can share one key, so it is not one process.
- **Each export is checked only with pqcota's own CBOM check,** which looks at the format and spec version. The
  official schema was checked on generated samples before release, not on every export.
- **The exported document is not signed.**
- The other limitations of v0.22.0 are unchanged.

---

## v0.22.0 — A stored source result can be written out and checked (2026-12-17)

**Goal** — let the source results that v0.21.0 began to keep be written out of the history, so that where an
observation came from can be followed and reproduced outside pqcota. Alongside: correct wording that read as if
OpenSSL provider injection stopped at 3.4, and build with Go 1.26.12 and `golang.org/x/net` v0.64.0, which fix two
reported vulnerabilities. **The contract, the ruleset version, the content fingerprint rule, the signature and the
database schema are unchanged.**

### Built

- **`pqcota-inventory -source-result <hash rule>:<hash> -out <file>`** writes one stored source result to a file. Give
  the hash rule and the full hash as `-observation` shows them. `-part` picks what is written:
  - `result` (default): the whole result as JSON, with its envelope, CBOM, raw capture, connections and signature;
  - `cbom`: the CycloneDX body byte for byte. For a CBOM loaded with `pqcota-cbom-ingest <file> <node>`, it is the
    file that was loaded;
  - `raw`: the raw capture byte for byte, with its format (`raw_format`) given on standard error.
- **The hash is checked before anything is written, for every part.** The stored result as a whole has to hash to the
  hash asked for; `cbom` and `raw` are checked through the whole result too. Only the rule
  `pqcota-result-canonical/v1` is checked, and an unknown rule is refused before the database is opened. If the check
  fails, no file is created and the status is 1.
- **The signature in the file is the one on the first copy received.** A result loaded again may arrive with another
  signature; those signatures, and whether each was verified, stay in each load attempt (`-observation`), and the file
  does not stand for them.
- If the part asked for is empty (a capture with connections only has no CBOM), or the file already exists, nothing is
  written and the status is 1. A malformed reference, a missing `-out`, or another query option alongside stops with
  status 2 before connecting. The bytes are never printed to the terminal.
- **`-observation` shows the full 64-character hash** of each source result, so it can be passed on as it is.
- A CBOM kept with `pqcota-cbom-ingest --source-evidence` is not a source result; `pqcota-source-evidence --input`
  already writes those out. Generating a new CycloneDX document from the inventory is not part of this release.
- The rules are in the [inventory command reference](https://github.com/randyinthedev-hash/pqcota-inventory/blob/main/cmd/README.md#pqcota-inventory).
- **Go toolchain and dependencies.** The published programs are built with **Go 1.26.12** (the `toolchain` line in
  `go.mod`) and `golang.org/x/net` **v0.64.0**. They fix GO-2026-7051 (excessive resource use when converting a long
  host name with IDNA) and GO-2026-7052 (excessive CPU use in `ReverseProxy` when forwarding many trailers). With
  Go 1.26.11 and `x/net` v0.62.0, `govulncheck` reported both in all five repositories, through call paths starting
  at `fmt.Fprintf` and `exec.Command`; whether those paths can be reached in practice was not examined. `x/sys`
  v0.50.0, `x/text` v0.44.0 and `x/sync` v0.25.0 were raised with `x/net`. `govulncheck` now finds no vulnerabilities
  in the five repositories.
- **Tests.** Each case runs on the in-memory store, and the command cases also on PostgreSQL:
  - each part written from a collector result loaded twice matches what was stored: the result hashes to its hash and
    keeps the first copy's signature, the CBOM and the raw capture are byte for byte;
  - an external CBOM, CycloneDX 1.6 and 1.7, comes back as the file that was loaded;
  - an empty part, a missing hash, a hash from another organization and an unknown hash rule write nothing;
  - a stored result changed in its CBOM, its raw format or its node is refused for all three parts, while a changed
    signature passes, because the hash does not cover it; with the check left only on `result`, the `cbom` and `raw`
    cases fail;
  - an existing file is left as it was (status 1), and argument errors stop with status 2 before connecting;
  - PostgreSQL and the in-memory store write the same bytes, and the hash shown by `-observation` writes the result out.

  Before tagging, the release candidate passed `make all` (the documentation and prose gates of the five repositories
  included), `go test` in the five repositories against PostgreSQL, and `govulncheck`. The Java sidecar
  (`collector.jar`) was not built in that check, because the container had no `javac`; the release workflow built it,
  and the published JAR passed the checks below. **The demo image (`demo/Dockerfile`, now on `golang:1.26.12`) was not
  built.**
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - all 46 programs are built with Go 1.26.12 and show the pqcota modules at v0.22.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - `collector.jar` carries v0.22.0, the pqcota-discovery tag commit and `dirty=false`;
  - the commits in the manifest equal the `v0.22.0` tag commits of the five repositories, and rebuilding the tag gave
    the same SHA-256 for all 46 programs;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.22.0` and
    the commit taken from the tag; a copy with one byte changed, another tag and another commit were rejected.

  The released `pqcota-inventory`, whose SHA-256 matched the manifest, was run against PostgreSQL. A signed
  `pqcota-nodescan` result with a CBOM and a raw capture was loaded three times, the third time with only its signature
  changed, and stayed one observation and one source result. Written out with the hash `-observation` showed, `result`
  had the same content and the first copy's signature, and loading it again was recognized as the same result; `cbom`
  and `raw` were byte for byte, and each file's SHA-256 matched the one given on standard error. A CBOM loaded with
  `pqcota-cbom-ingest` came back as the file loaded. An empty CBOM and an empty raw capture, a missing hash, an unknown
  hash rule (refused before connecting) and an existing file gave status 1, argument errors status 2, and a stored
  result changed in the database was refused for all three parts. None of these left a file.

### Fixed

- **Wording put an upper limit of OpenSSL 3.4 on provider injection.** The header of a generated provider-injection
  fragment said `OpenSSL 3.0-3.4 provider injection`, and the supported-systems table, the migration primer, the
  provisioning examples, the demo and the contract comment split "3.5+: a configuration fragment only, 3.0–3.4: a
  provider". The generator never reads the OpenSSL version: a plan choosing `PROVIDER_INJECT` for a 3.5+ node got the
  same fragment, under a header that named 3.0–3.4. OpenSSL has had the provider interface since 3.0, so on 3.5+ a
  provider is still how to add what the built-in one lacks (other algorithms, the FIPS module, an HSM). The header now
  says `OpenSSL 3.0+ provider injection` and the documents say when each applies. Nothing generated behaves
  differently. This was there from v0.1.0. The demo's real-provider stage still picks a 3.0–3.4 node, and now says
  why: its before-and-after count of ML-KEM algorithms has to start from zero.

### Compatibility

- No change to the contract, the ruleset version, the content fingerprint rule, the signature or the database schema.
- The first line of a generated OpenSSL provider-injection fragment changes (a comment). Anything that compares
  generated fragments byte for byte will see it.
- `-observation` prints full hashes in its source-result table, so those lines are longer.
- `pqcota-inventory` refuses `-source-result` next to its other query options, and `-part` or `-out` without it.

### Known limitations

- **One source result at a time.** There is no option to write out every source result of an observation.
- **The `result` file is not the bytes that were received.** The store keeps results as JSON, so key order and spacing
  differ; the result, and its hash, are the same.
- **The hash does not cover the signature,** so the check does not show that the stored signature is unchanged.
- Results loaded before v0.21.0 were not kept, and pruning removes the source results of the observations it deletes;
  those cannot be written out.
- The other limitations of v0.21.0 are unchanged.

---

## v0.21.0 — Each observation knows the results it came from (2026-12-08)

**Goal** — tie every observation to the collection results it was made from, and make loading the same results again
idempotent ([pqcota#9](https://github.com/randyinthedev-hash/pqcota/issues/9)). Until v0.20.0 an observation record held
only a load time and a snapshot: which result files it came from, when they were originally collected, and whether a
load was a repeat of an earlier one could not be told from the history. **The contract, the ruleset version, the
content fingerprint rule and the signature are unchanged. The database gains four tables, four columns on the
observation table and their indexes; nothing is changed or removed.** Run `pqcota-inventory -init-schema` after
upgrading.

### Built

- **Source results.** Every load stores each accepted result once, identified by a hash rule and a hash:
  `pqcota-result-canonical/v1` and the SHA-256 of the signed content (`sign.Canonical`, the same value the refusal
  records use). The first copy received is kept, with its collector and its `collected_at` time. The signature is not
  part of the hash, so the same content signed with another key is the same source result. Results from the CBOM path
  have no collector and no collection time, and are stored as such.
- **An observation is one node's set of results in one load.** The set has no duplicates: the same result file appearing
  twice counts once, and the order of the files does not matter. The same list feeds both the normalization and the
  observation key.
- **Loading the same results again returns the existing observation.** An observation key is made from the set of source
  results and the processing conditions (the ruleset version and the asset scope policy). When a node's set is loaded
  again under the same conditions, nothing new is stored and the existing observation is returned; the node's current
  snapshot does not move, so reloading an older result no longer makes it current. A unique index stops a second
  observation with the same key even when two loads run at once; the load that loses rolls back and returns the
  existing observation.
- **Every load attempt is recorded,** created or reused, with what was checked for each result in that attempt: the
  signature received, whether it was verified, the mode (`key-list`, `collector-bound`, `node-bound` or `none`) and the
  fingerprint of the key that matched. Key values are never stored. A result first loaded unverified and later loaded
  with a key file keeps one observation and two attempts with their own facts. When one load holds the same result
  signed with two keys (an old and a new key during rotation), it is one source result, but the attempt keeps both
  signatures and both key fingerprints.
- **Reprocessing.** The same results under another ruleset or asset scope make a new observation, marked as a
  reprocessing of the first one with those results. The earlier observation is left as it was.
- **Original observation time and load time are kept apart.** An observation shows its load time and, through its source
  results, the `collected_at` time of each result. Edge times such as `last_seen` stay in each stored result even when
  snapshots fold.
- **`pqcota-inventory -observations <node>`** lists a node's observations; **`-observation <seq>`** shows one
  observation's source results and every load attempt with its signature checks. `pqcota-ingest` reports reused nodes
  and duplicates on separate lines.
- **Pruning removes the sources of the observations it deletes:** their links, their load attempts, and source results
  that nothing else refers to. A kept observation marked as reprocessing a deleted one loses the mark. The retention
  record counts what was removed. Reloading is recognized only while the observation is kept.
- Everything for one node's observation is written in one transaction under the node's lock: source results, snapshot,
  observation, links and the load attempt. A failure leaves none of them.
- The rules are in the [inventory command reference](https://github.com/randyinthedev-hash/pqcota-inventory/blob/main/cmd/README.md#pqcota-ingest).
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`), as in v0.20.0.
  `govulncheck` found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - all 46 programs are built with Go 1.26.11 and show the pqcota modules at v0.21.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - `collector.jar` carries v0.21.0 and the pqcota-discovery tag commit;
  - the commits in the manifest equal the `v0.21.0` tag commits of the five repositories, and rebuilding the tag gave
    the same SHA-256 for all 46 programs;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.21.0` and
    the commit taken from the tag; a copy with one byte changed, another tag and another commit were rejected.

  The released programs were run against PostgreSQL: `-init-schema` created 15 tables; a signed `pqcota-nodescan` result
  loaded without verification made a new observation, the same result loaded again with a key file and then from a
  folder holding it twice was reused both times (`reused: 1`, `duplicates: 1`), and `-observation` showed one source
  result and three load attempts, unchecked first and then verified with the key's fingerprint, never the key.
- **Tests.** Each case runs on the in-memory store and on PostgreSQL:
  - a set of two results gives one observation and two source results; loading it again returns the same observation,
    with a second attempt, and an older set loaded again after a newer one leaves the newer snapshot current;
  - another ruleset and another asset scope each make a new observation marked as a reprocessing, with the same source
    hashes;
  - a result with the same content and a new collection time makes a new observation on the same snapshot; in one load,
    a node with new results gets a new observation while a node with carried-over results gets its old one back; one
    new collector result among carried ones makes a new observation that links both;
  - two results that differ only in an edge's `last_seen` share a snapshot, and each observation reads its own value;
  - an unverified load and a later verified load of the same results share one observation and keep two attempts with
    their own signature, mode and key fingerprint;
  - the same result signed with two keys in one load, in either order, is one observation with one source result and
    an unchanged `observed_count`, and each attempt keeps both signatures and both key fingerprints;
  - the same file twice in a load and a changed file order make no new observation and do not double `observed_count`;
  - the same CBOM loaded twice is one source result without a collector or a collection time;
  - after pruning, the deleted observations' links, attempts and unreferenced source results are gone, a reprocessing
    mark pointing at them is cleared, and loading their results again makes a new observation.

  PostgreSQL only: two concurrent loads of the same set give one observation and both return it; with the node lock
  skipped, two loads that both start writing still both succeed and return the same observation, the second through
  the unique index; a failure while storing source results leaves no snapshot, observation,
  link or attempt; observations loaded the old way are listed with no source record. Command tests cover the two new
  query options, their refusal next to other options, and the table count of `-init-schema` (now 15).

### Fixed

- **The same result loaded twice in one load counted its edges twice.** When a folder held the same result file twice,
  normalization added the edges' `observed_count` together. This was there from v0.9.0, when edges of the same connection
  began to be merged; before that the edge was listed twice. The set of results is now deduplicated first.

### Compatibility

- No change to the contract, the ruleset version, the content fingerprint rule or the signature. The database changes
  are additions; observations written before v0.21.0 keep empty source columns and are listed as having no source
  record. Nothing is filled in afterwards.
- Run `pqcota-inventory -init-schema` after upgrading (as after every upgrade). The query commands refuse to start until
  the new tables exist.
- The ingest summary's `identical` count no longer includes reused nodes; they have their own line.
- `pqcota-inventory` refuses to combine its query options (`-history`, `-snapshot`, `-diff`, `-topology`,
  `-observations`, `-observation`) with each other.

### Known limitations

- **Reprocessing can move the current snapshot.** It is a load, and the current snapshot still follows the load order:
  reprocessing an older set of results under a new ruleset can make that older state current again.
- **Reloads are recognized only while the observation is kept.** After pruning, the same results make a new
  observation.
- **The hash rule depends on the signed fields.** If a contract change widens `sign.Canonical`, the rule version will
  change and the same result will get a new identity.
- **Collectors still do not fill `first_seen` and `last_seen`.** The stored results keep whatever was sent.
- The other limitations of v0.20.0 are unchanged.

---

## v0.20.0 — The inventory draws the connections it holds (2026-11-23)

**Goal** — draw, from the central inventory, which node connected to which and through which app, without going back to
the result files. Until v0.19.0 only `pqcota-discover-view` drew a topology, from a folder of result files and with a
separate IP map. **The contract, the ruleset version, the database schema, the collectors and the signature are
unchanged.** The new view reads what is already stored and decides nothing.

### Built

- **`pqcota-inventory -topology <out.dot | ->`** writes Graphviz DOT from every node's current snapshot.
  - **One line is one stored record.** A connection observed on both nodes is two lines: the client node's record from
    its app to the peer, and the server node's record from the peer to its app. Each line names the observing node, the
    role and that record's count; the two counts are not added up. Pairing the two records is left for later.
  - A record whose role was not confirmed is a dashed line with no arrow, including role-less records written by
    earlier versions.
  - **The app at each end is the observing node's**, since a record only knows that side's app. An app's kind lists
    every non-empty kind reported for that key. Apps and libraries stay within their own node even when a node ID or
    an app key contains the same characters.
  - **A peer is tied to a node only when its IP belongs to exactly one registered endpoint**; an unregistered address,
    or one shared by several registered nodes, is a box that says which. A peer named only by its node ID and without a
    snapshot is marked `registered` only when it is in the registered endpoints. The peer address is read by its form, so
    older records (`10.0.1.99:22` without a role) and IPv6 client records written without brackets (`fd00::20:8443`)
    still reach their node.
  - **Libraries hang off an app by a dotted line** when they were observed in the same snapshot of the same node with
    the same non-empty app key. The legend says that this is not evidence that the connection used them.
  - **Each node shows the last time its current snapshot was loaded** (UTC), or, for older history without load
    records, when the snapshot was created. The top of the picture says that load times differ per node.
  - The output is deterministic: the same inventory gives the same bytes. With `-` the DOT goes to standard output and
    a one-line summary to standard error. It creates no tables and takes no other query option.
- The rules are in the [inventory command reference](https://github.com/randyinthedev-hash/pqcota-inventory/blob/main/cmd/README.md#pqcota-inventory).
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`), as in v0.19.0.
  `govulncheck` found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - all 46 programs are built with Go 1.26.11 and show the pqcota modules at v0.20.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - `collector.jar` carries v0.20.0 and the pqcota-discovery tag commit;
  - the commits in the manifest equal the `v0.20.0` tag commits of the five repositories, and rebuilding the tag gave
    the same SHA-256 for all 46 programs;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.20.0` and
    the commit taken from the tag; a copy with one byte changed, another tag and another commit were rejected.

  The end-to-end TLS run was repeated with the released programs and passed all ten checks, including the topology:
  the client's and the server's records are two lines, each with its observing node, its role and `×3`, and the server's
  nginx app carries `libssl.so.3` and `libcrypto.so.3 3.5.8` by dotted lines.
- **Tests.**
  - Unit tests draw one inventory that holds every case: a connection observed on one side, the same connection
    observed on both sides (exactly two lines, each `×3`, no `×6`), unconfirmed roles in the current and the older form,
    a shared and an unregistered IP, IPv6 and `::ffff:` peers, libraries with the same, another node's and an empty app
    key, load times and older history. Shuffling the input gives the same output. Three more cases keep two nodes'
    apps apart when their IDs share characters, keep an app's kind independent of record order, and do not call an
    unregistered peer node registered.
  - Command tests cover standard output and a file, refusing other query options, and an empty database (no tables
    are created). The both-sides case is also loaded into PostgreSQL and drawn by the command.
  - The end-to-end TLS run of v0.18.0 (two containers, nginx and `openssl s_client`) gained a topology step: the
    client's and the server's records are two lines, each `×3`, and the nginx app carries `libssl.so.3` and
    `libcrypto.so.3 3.5.8` by dotted lines.

### Compatibility

- No change to the contract, the ruleset version, the database schema or the collectors. The other views of
  `pqcota-inventory` are unchanged.

### Known limitations

- **A connection observed on both nodes is drawn twice.** Nothing in the records links them yet.
- **A peer is found only by its registered IP**, the address SSH reaches. A node reached on another of its addresses is
  drawn as an address.
- **The picture shows observed connections**, those that happened while netcap was watching, not the whole network.
- **A load time is not an observation time.** Loading the same result again updates it.
- **A record written by an earlier version with the server role on a client's IPv6 `ip:port`** can be read as a
  different IPv6 address, because without brackets the two forms cannot be told apart.
- The other limitations of v0.19.0 are unchanged.

---

## v0.19.0 — Every command tells its version (2026-11-23)

**Goal** — let anyone read which release a program is without installing Go. Until v0.18.0 no command had a version
option; the only way was `go version -m`, which needs Go. **The contract, the ruleset version, the database schema, the
signature and the build flags are unchanged.** The version is read from the Go build information already inside every
program, so the release build and the rebuild check work as before.

### Built

- **`--version` (or `-version`) on all 19 commands.** Given alone, it prints one line on standard output and exits 0:
  `pqcota-nodescan v0.19.0 (go1.26.11 linux/amd64)`. It does nothing else: it reads no key, opens no database, writes
  no file and captures nothing, and it is handled before any of that, so a wrong key setting or an unreachable
  `PQCOTA_DSN` does not change it.
- **Only a lone `--version` counts.** Given together with other arguments it is read like any other argument, because it
  can be a file name or a value: `pqcota-cbom-ingest --version web-01` still reads a file named `--version`. The commands
  that use flags answer `flag provided but not defined: -version` and exit 2, as before.
- **A build that is not a release says so.** The version comes from the module the command belongs to. A build that
  replaced that module shows what replaced it, with its version or local path, and `not a release build`; a build made
  inside one repository shows `devel`. The line never carries a commit; the release manifest lists the tag commits.
- The version line and how to read it are in the [build guide](docs/build.md#read-the-version-and-commit-of-a-program)
  and in each repository's command reference.
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`), as in v0.18.0.
  `govulncheck` found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - all 46 programs are built with Go 1.26.11 and show the pqcota modules at v0.19.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - `collector.jar` carries v0.19.0 and the pqcota-discovery tag commit;
  - the commits in the manifest equal the `v0.19.0` tag commits of the five repositories, and rebuilding the tag gave
    the same SHA-256 for all 46 programs;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.19.0` and
    the commit taken from the tag; a copy with one byte changed, another tag and another commit were rejected.

  The released programs were run with `--version` and `-version` alone, under broken key settings and an unreachable
  database, each in an empty directory. On Linux amd64, all 19 commands of the controller bundle printed exactly
  `<command> v0.19.0 (go1.26.11 linux/amd64)` and exited 0, 38 runs in all. On a real Windows 11 machine,
  `pqcota-cngscan.exe` and `pqcota-jvmscan.exe` printed `<command> v0.19.0 (go1.26.11 windows/amd64)`, 4 runs. No run
  wrote to standard error or created a file.
- **Tests.**
  - Unit tests cover the release, local-folder and module replacements (the real replacement and its version are shown,
    not only the version in `go.mod`), a build inside one repository, missing build information, and choosing the module a
    command belongs to by whole path elements (`pqcota` is not taken for `pqcota-discovery`).
  - A cross-stage test lists every command of the four stage repositories, builds them, and runs each with `--version`
    and `-version` under broken key settings and an unreachable database: exit 0, one line starting with the command name,
    nothing on standard error, nothing written. A new command without `--version` fails this test. Mixed calls keep their
    old handling.
  - On a real Windows 11 machine, `pqcota-cngscan.exe` and `pqcota-jvmscan.exe` gave the same result.

### Compatibility

- No change to the contract, the ruleset version, the database schema, the signature or the build flags. A mixed call
  that contains `--version` behaves as in v0.18.0.

### Known limitations

- **The version line has no commit.** Use the release manifest, or `go version -m` for the module hashes.
- **`collector.jar` has no `--version`.** Its version and commit are in its own manifest (unchanged).
- The other limitations of v0.18.0 are unchanged.

---

## v0.18.0 — The node that accepts a connection records it too (2026-11-19)

**Goal** — record the connections a node accepts, not only the ones it opens. Until v0.17.0 netcap emitted an edge
only when the observing node was the client, so a service running on a node had no edge at all, and on the server
side the `app_key` link between "this process loaded that library" (nodescan) and "this is what it negotiated"
(netcap) was empty. **The contract fields, the ruleset version and the database schema are unchanged** (the contract
gains comments only), **and so is the signature check**: a record is always written under the node that observed it,
so it passes the v0.17.0 node check as before.

### Built

- **Server-side records.** When the observing node accepted the connection, netcap writes a record with
  `role = SERVER`, `dst_addr` = the client's IP **without a port** and `port` = the port it accepted on. A client record
  is as before (`dst_addr` = server IP and port). The client's source port changes on every connection, so it is not
  put in the record, and reconnections from the same client to the same port are counted in one record. An IPv6 client
  address is written without brackets.
- **The role comes from what was seen on the wire, not from port numbers.**
  - TLS: whoever sends the ClientHello is the client and whoever sends the ServerHello is the server, so with the
    direction of the packet either message is enough.
  - SSH: both sides send the same message, so the role comes from the SYN that opened the connection: sent by the
    observing node means client, received means server. If the SYN was not seen, the node is the server only when a
    listening socket accepts that local address and port: the same address, `0.0.0.0` for IPv4, `::` for IPv6, or an
    IPv4-mapped `::ffff:` address. Otherwise the role is **not confirmed** (`UNSPECIFIED`): the record keeps the peer's
    IP, port 0 and no negotiated group. A missing listener is not taken as proof of the client side, because an
    accepted connection outlives a closed listener. A `::` listener is not used for an IPv4 connection, because
    whether it is `IPV6_V6ONLY` cannot be read from `/proc`. If the socket table needed for the address family cannot
    be read, the role is not confirmed either.
  - Neither guesses from which port is lower.
- **A server record is attributed to the process that accepted the connection** (for example the nginx worker or the
  sshd process), found by the accepted socket's two endpoints.
- **A connection observed on both nodes is two records**, one under each node, each with its own app. They are not
  merged.
- **What the views show:**
  - an arrow for the role: `web-01 → 10.0.0.9:443` (opened), `web-02 ← 10.0.0.1 (on :443)` (accepted),
    `↔ 10.0.0.7 (role not confirmed)`;
  - under the totals of `pqcota-inventory`, a `by role` line that counts client side, server side and role not
    confirmed separately, printed only when there are server-side or unconfirmed records. A record with no role is
    counted as not confirmed, whenever it was saved;
  - in `pqcota-inventory -snapshot`, under each connection, the libraries observed in the same snapshot with the same
    app key as that edge:
    `same app key in this snapshot: libssl.so.3, libcrypto.so.3 3.5.8 (not evidence that this connection used it)`.
    It is not evidence that the connection used those libraries. An app key such as an executable path or a systemd
    unit can be shared by several processes, so it does not even show that the process that handled the connection
    had them loaded;
  - an app declared by a person is shown only on client records, because a declaration names the server address;
  - the topology drawn by `pqcota-discover-view` points from the side that opened the connection to the side that
    accepted it, and draws an unconfirmed record as a dashed line without an arrow.
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`), as in v0.17.0.
  `govulncheck` found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - all 46 programs are built with Go 1.26.11 and show the pqcota modules at v0.18.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - `collector.jar` carries v0.18.0 and the pqcota-discovery tag commit;
  - the commits in the manifest equal the `v0.18.0` tag commits of the five repositories, and rebuilding the tag gave
    the same SHA-256 for all 46 programs;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.18.0` and
    the commit taken from the tag; a copy with one byte changed, another tag and another commit were rejected.

  The two end-to-end runs were repeated with the released programs, with the same scope as before: TLS through loading
  and the views passed all nine checks, and SSH through the netcap results passed all nine checks.
- **Tests.**
  - An end-to-end run with TLS passed all nine checks: two containers (nginx and three `openssl s_client`
    connections), real collectors, signed with node keys and loaded with a key file into Postgres. It checked:
    - the server record (`← 172.20.0.3 (on :443)`, `observedCount 3`, app `/usr/sbin/nginx`) passes the node check;
    - the same snapshot lists `libssl.so.3` and `libcrypto.so.3 3.5.8` under the same app key, and the
      `-snapshot` line shows them;
    - the client record is `→ 172.20.0.2:443`, `observedCount 3`, app `/usr/bin/openssl`;
    - both records negotiated `X25519MLKEM768`;
    - the `by role` line counts one record on each side;
    - after upgrading from the v0.17.0 netcap, `-diff` shows the server record as added.
  - An end-to-end run with SSH (OpenSSH 9.6 server, OpenSSH 10.0 client) passed all nine checks. It did not load
    into a database; it checked the netcap results only:
    - a connection whose SYN was seen is `SERVER` with app `/usr/sbin/sshd` on the server, and `CLIENT` with app
      `/usr/bin/ssh` on the client, with the same negotiated group;
    - a connection whose SYN was not seen is `SERVER` on the server, from its `0.0.0.0:22` listener (its `:::22`
      listener is not used), and not confirmed on the client;
    - re-keying inside the window on a connection opened before it leaves no record on either side.
  - Unit tests cover:
    - the four TLS cases (client or server node, ClientHello or ServerHello only);
    - SSH with and without the SYN, a client on a low port and a server on a high port;
    - a listener on the same port but another local address, a `::` listener for IPv4, and an unreadable socket table;
    - server records with IPv4 and IPv6 and the reconnection count;
    - the arrows, the `by role` line with old records and the same-app-key line.

### Fixed

- **A client record could carry the server role.** The role was taken from the message seen: a client node that saw
  the ServerHello and missed its own ClientHello wrote `role = SERVER` on its own client record. This was there from
  v0.1.0. The `dst_addr` and `port` were right (the server's), only the role was wrong; such a record is now
  `CLIENT`.
- **Some unattributed connections had the wrong reason.** When netcap could list a process's descriptors but was
  denied reading the links (another user's process without `CAP_SYS_PTRACE`, as for root inside a container), it
  reported `socket closed between capture and lookup`. This was there from v0.3.0, when attribution was added. The
  connection was still left unattributed; only the reason was wrong. It now counts as not visible, so the reason names
  missing permission.

### Compatibility

- No change to the contract fields, the ruleset version, the database schema, the signature or the node check. Data
  written by v0.17.0 is read as before.
- **After upgrading netcap, a server node's next snapshot changes**: its accepted connections are new records, so
  `-diff` lists them as added. Nothing about that node's assets changed.
- **The totals count records, not connections.** Where both nodes are observed, a connection appears once on each side.
  The `by role` line keeps the sides apart; do not add them up as a number of connections.
- **Records saved before v0.18.0 keep the role they were written with.** A client record that carried the server role
  (see Fixed) is counted on the server side and shown with `←` until that node is observed again.
- A declared app is no longer shown on a record whose role is not `CLIENT`. Before v0.18.0 netcap wrote no
  unconfirmed records, so this affects only client records that carried the server role (see Fixed).

### Known limitations

- **An SSH connection that was already open when the observation started can be missing.** Its first key exchange
  happened before the window, and a later re-key is encrypted, so netcap cannot see it and writes no record.
- **An SSH connection whose SYN was not seen has no confirmed role on the client side**, and on the server side only
  when an IPv4 listener or an IPv4-mapped address shows it. An IPv4 connection accepted only by a `::` listener stays
  not confirmed.
- **The listener evidence can be wrong in one case**: a client socket bound on purpose (for example with
  `SO_REUSEPORT`) to the same address and port as a listener, with its SYN not seen, is taken for the server side.
- **The two records of one connection are not paired.** Nothing in the records links the client record on one node to
  the server record on the other.
- **The same-app-key line is not evidence of use.** It lists the libraries observed in the same snapshot with the same
  app key as the edge. Several processes can share an app key (an executable path, a systemd unit), a process can
  load several libraries, and the packets do not say which one handled the connection. `libssl.so.3` is shown without a version because nodescan reads the version from
  libcrypto only (unchanged).
- **A server record gets its app only if the connection is still open when netcap looks up the socket**; for SSH that
  is at the end of the window. Inside a container netcap needs `CAP_SYS_PTRACE` to read another user's descriptors;
  without it the reason now says so.
- The other limitations of v0.17.0 are unchanged.

---

## v0.17.0 — A signature has to use a key allowed for the collector ID and the node it names (2026-11-18)

**Goal** — make the ingest check that a result was signed with a key allowed for both the collector ID and the node
ID written in the result. Since v0.15.0 a key could be bound to a collector ID, but a result signed with it passed
whatever node it named, so a key taken from one node could write results for every node. **The contract, the ruleset
and the database schema are unchanged, and the collectors are unchanged**: the signature already covers the node.
What is new is a key file that says which key belongs to which nodes and collectors, and what the ingest checks with it.

**Existing settings keep working.** `PQCOTA_VERIFY_KEY` in either form behaves as in v0.16.0. Moving to the key file
is done in the order below: add the new public keys to the current setting first, then switch the collectors one by
one, then check, then switch the ingest.

### Built

- **A key file, `PQCOTA_VERIFY_KEY_FILE`.** One line per key: the node ID, the collector IDs (comma-separated) and the
  public key. A result is checked only against the keys on the lines for its collector ID and its `target_node_id`. A
  result for a node or collector with no line, a result signed with a key from another line, and a result with no
  signature are refused before anything is stored, with the reason recorded, for example `signature does not match the
  keys registered for openssl-collector on web-02; it matches a key registered for openssl-collector on web-01`. A
  signature is always required, declarations are checked too, and the ingest does not try other lines.
- **The node a result writes about must be the node it was signed for.** App declarations are stored under the source
  node of their edges, and the views show an edge's source node as where the traffic left. With the key file, a result
  whose edge source node (`src_node_id`) is not its `target_node_id` is refused as a whole. The other end of an edge is
  not restricted. The collectors and declaration tools of this release already write results this way.
- **`*` in the node column** matches every node. It is meant for the declaration tools, which sign declarations for many
  nodes at once. Listing a collector that runs on a node under `*` gives a warning.
- **Approved node IDs.** A line names a node ID the operator has approved: the node argument given to the collectors,
  or a self-assigned `node:…` ID checked on the machine and compared with the deployment record. `host://local` cannot
  be listed.
- **The file is read once** when `pqcota-ingest` starts, and what was read is used for the whole run. A missing or
  unreadable file, a malformed line, a wrong key, `host://local`, a repeated key for one node and collector, or
  `PQCOTA_VERIFY_KEY` set at the same time stops it with status 2 before any result is read. The message gives the
  line number and does not print the key.
- **Warnings, apart from errors**: a key listed for several nodes, a node collector under `*`, nodes that are in the key
  file and not in the scope list or the other way round, and **file permissions**: the account running the ingest can
  write the key file or its directory, or the file is writable by its group or others. Warnings do not stop the ingest.
- **`pqcota-ingest -verify-keys`** uses the same check as loading, signature and source node, and with a key file also
  shows the line that matched. It stores nothing.
- **`pqcota-keygen -node <node-id> -collector <ids>`** prints the key-file line, and the bound `PQCOTA_VERIFY_KEY` form
  for the same key so it can be added to the current setting first.
- The key file, the steps for moving to it, and who may change the file are in
  [environment variables](docs/environment-variables.md#binding-keys-to-nodes).
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`), as in v0.16.0.
  `govulncheck` found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - all 46 programs are built with Go 1.26.11 and show the pqcota modules at v0.17.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - `collector.jar` carries v0.17.0 and the pqcota-discovery tag commit;
  - the commits in the manifest equal the `v0.17.0` tag commits of the five repositories, and rebuilding the tag gave
    the same SHA-256 for all 46 programs;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.17.0` and
    the commit taken from the tag; a copy with one byte changed, another tag and another commit were rejected.

  The end-to-end run with the released programs passed all fourteen checks:
  - a result re-signed for another node, and a declaration or observation whose edge source node differs from the signed
    node, are refused and store nothing;
  - `-verify-keys` and the real load give the same verdicts and reasons on the same input, and the refused results leave
    no node identity conflict and no snapshot;
  - the move to a key file in the documented order works: old and new keys both load, the check run with
    `env -u PQCOTA_VERIFY_KEY` passes once every node has switched, and old keys are refused after the switch.
- **Tests.** Unit and command tests cover:
  - a key listed for `web-01` passes for `web-01` and is refused for `web-02`, with both nodes in the reason;
  - unlisted nodes, unsigned results, `*` lines, rotation and a key shared by two nodes;
  - a declaration or an observation whose edge source node differs from the signed node is refused and stores nothing;
  - only results that pass both checks go into the node identity check;
  - configuration errors stop the command before any result is read, and permission warnings are separate.

  A cross-stage test signs the output of netcap, jvmscan and both declaration tools with node keys and loads it with a
  key file. An end-to-end run on Linux with the real collectors and Postgres passed all thirteen checks, including
  the migration in the documented order.

### Compatibility

- No change to the contract, the ruleset version, the database schema or the collectors. Data written by v0.16.0 is read
  as before.
- `PQCOTA_VERIFY_KEY` in the legacy and the collector-bound form behaves as in v0.16.0. The source-node check applies only
  with the key file.
- `pqcota-keygen -collector` now takes several IDs, comma-separated, and prints one bound entry for each. With one ID the
  output is as before.

### Known limitations

- **A key listed for several nodes does not tell those nodes apart.** A collector holding it can sign as any of them.
  `pqcota-ingest` warns, and does not refuse.
- **A `*` line is not bound to any node.** Whoever holds that key can sign, for the collector IDs on the line, results
  that name any node. It is meant for the declaration tools.
- **The machine fingerprint is not bound to the key.** The signature covers the fingerprint, but the key file binds a key
  to node IDs only: a collector holding a node's key can write any fingerprint under that node. The node identity check
  still shows a node ID seen with different fingerprints.
- **The key file is trusted as it is.** If the account that runs the ingest can write the file or its directory, it can
  change which keys are trusted; the warning says so but does not stop it.
- **`pqcota-cbom-ingest` does not check signatures** (unchanged).
- The other limitations of v0.16.0 are unchanged.

---

## v0.16.0 — The database schema is created on purpose, and the query commands only read (2026-11-18)

**Goal** — give the database an official way to be set up, and keep the query commands from changing it. Until now
there was no setup step: whichever command opened the store first created the tables, query commands included, and the
metadata and provisioning-record tables were created even with `PQCOTA_AUTO_DDL=0`. A query on an empty or wrong
database therefore created tables, an account that could only read could not run `pqcota-inventory`, and a loading
account had to own the tables. **The contract, the ruleset and the tables and columns are unchanged.** What changed is
which commands create tables, what `PQCOTA_AUTO_DDL=0` covers, and how a missing schema is reported.

**Set up a new database with `-init-schema`, and run it again after upgrading.** Existing databases keep working: their
tables are already there. A query command on a database that was never initialized now stops instead of creating tables.

### Built

- **`pqcota-inventory -init-schema` and `pqcota-records -init-schema`.** The first creates the inventory tables (history,
  machine metadata, source evidence), the second the provisioning-record table. Each runs in one transaction: if any
  statement fails, nothing is changed and it exits with status 1. The last line, `schema ready: N created, M already
  present`, is printed only after the transaction was committed and every table and column was checked again. If the
  connection is lost while committing, it says it could not confirm whether the change was made, prints no success
  line, and asks you to restore the connection and run it again. Running it again changes nothing that is already there
  and adds what a newer version needs. It does not read `PQCOTA_AUTO_DDL`. Without `PQCOTA_DSN`, or together with
  `-history`, `-snapshot`, `-diff` or an argument, it refuses with status 2 before connecting.
- **The query commands no longer create tables.** `pqcota-inventory` and `pqcota-records` open the store without running
  any schema statement, as `pqcota-source-evidence` and `pqcota-approve` already did, so they run with an account that
  has only `SELECT`.
- **`PQCOTA_AUTO_DDL=0` covers every pqcota table.** The machine metadata store (`pqcota-hosts`, `pqcota-profile`) and
  the provisioning-record store (`pqcota-provision`) now follow it like the history store. With it, a loading account
  needs only `SELECT`, `INSERT`, `UPDATE`, `DELETE` and `USAGE` on the sequences. This closes the limitation recorded
  since v0.10.1. Unset, the writing commands create their tables as before.
- **A missing schema is told apart from a missing privilege.** Opening without schema statements checks every table and
  column that store uses. A missing table or column names it and points to `-init-schema`. A table the account cannot
  read, or a schema it has no `USAGE` on, names the privilege and does not suggest initializing, because initializing
  would not change it. Connection and authentication errors are reported as they are.
- **Setting up and moving a database** are described in [setting up the database](https://github.com/randyinthedev-hash/pqcota-inventory/blob/main/cmd/README.md#setting-up-the-database):
  - Three roles: one that creates the schema and owns the tables, one that loads, one that reads.
  - Two kinds of grant: `GRANT … ON ALL TABLES` for the tables that exist now, and `ALTER DEFAULT PRIVILEGES` for the
    tables the schema role creates later. The second alone grants nothing on a database that already has tables.
  - A database whose tables another role created: `-init-schema` run by a new role fails with `must be owner of table …`
    and changes nothing. Either run it as the current owner, or move the ownership with
    `ALTER TABLE … OWNER TO <schema role>` first.
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`), as in v0.15.0.
  `govulncheck` found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing):
  - the checksums of all seven files in `SHA256SUMS` match, and the manifest matched the downloaded assets;
  - all 46 programs are built with Go 1.26.11 and show the pqcota modules at v0.16.0 with `h1:` hashes and no
    `replace`; `govulncheck -mode=binary` found no vulnerabilities in any of them;
  - `collector.jar` carries v0.16.0 and the pqcota-discovery tag commit;
  - the commits in the manifest equal the `v0.16.0` tag commits of the five repositories, and rebuilding the tag gave
    the same SHA-256 for all 46 programs;
  - all 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.16.0` and
    the commit taken from the tag; a copy with one byte changed, another tag and another commit were rejected.

  The end-to-end run with the released controller tools passed all fifteen checks: both initialization commands create
  the tables and change nothing when run again, a `SELECT`-only account queries, a DML-only account loads with
  `PQCOTA_AUTO_DDL=0`, and a failed initialization prints no success line. A lost reply to the commit is covered only by
  the test connection, not by the end-to-end run.
- **Tests.** Against Postgres:
  - initializing an empty schema and running it again;
  - a failure in a later step leaves no table from the earlier steps, and running again after the fix succeeds;
  - a missing table and a missing column point to `-init-schema`; no `USAGE`, no `SELECT`, a wrong password and an
    unreachable server do not;
  - a loading account with only DML privileges opens the writing stores with `PQCOTA_AUTO_DDL=0`.

  A test connection whose commit fails shows the "could not confirm" message and no success line, and the commands
  refuse `-init-schema` with other options. An end-to-end run on Linux with PostgreSQL 16 passed fifteen checks. It used
  the programs built from this release and a database first created by v0.15.0. Among the checks:
  - the three roles with the documented grants;
  - a table created later is usable through the default privileges;
  - an existing database moved to a schema role both ways;
  - an interrupted initialization run again.

### Compatibility

- No change to the contract, the ruleset version or the tables and columns. Data written by v0.15.0 is read as before.
- **On a database that was never initialized, `pqcota-inventory` and `pqcota-records` stop with status 1** and point to
  `-init-schema`. Before, they created the tables and printed an empty view.
- **With `PQCOTA_AUTO_DDL=0`, the metadata and provisioning-record tables are no longer created.** A new installation
  runs `-init-schema` first. An existing one already has them.
- **The check on opening is wider.** Where the store is opened without schema statements (the query commands, and the
  writing commands with `PQCOTA_AUTO_DDL=0`), every table and column of that store is checked. Before, the history
  store checked one table when writing and three when reading. An installation with `PQCOTA_AUTO_DDL=0` that upgrades
  without running `-init-schema` now stops when it opens the store, not at its first write.
- An account that only reads needs `USAGE` on the schema and `SELECT` on the tables. Before, the query commands also
  needed the right to run schema statements.

### Known limitations

- **Upgrading needs `-init-schema` when a release adds tables or columns**, and the release notes say so. Installations
  that leave `PQCOTA_AUTO_DDL` unset get them automatically, through the owner of the tables, as before.
- The limitations of v0.15.0 are unchanged.

---

## v0.15.0 — A signature has to use a key listed for the collector ID it names (2026-11-13)

**Goal** — make the ingest check that a result was signed with a key registered for the collector ID written in the
result, not only that someone signed it. What a signature confirms is a key allowed for that ID: one key can be
registered for several IDs, and then those IDs are not told apart. Until now
`PQCOTA_VERIFY_KEY` was a list of keys: a result signed with any listed key passed whatever collector ID it carried,
so whoever held one key could load results under any collector's name. **The contract, the ruleset and the database
schema are unchanged.** What changed is the form `PQCOTA_VERIFY_KEY` accepts, what the ingest does with it, and which
tools sign.

**With the old key list, the way the ingest verifies stays the same.** It now prints a warning. Collectors and the
declaration tools sign whenever `PQCOTA_SIGN_KEY` is set, and stop with an error if they cannot sign with it. Move to the
new form in the order below: central tools first, then the collectors, then the check, then the new value. Switching
the ingest first cuts off every collector that does not sign yet.

### Built

- **Keys bound to collector IDs.** `PQCOTA_VERIFY_KEY` now also takes `<collector-id>:<public key>` entries,
  comma-separated. In this bound form a result is checked only against the keys listed for the collector ID it carries.
  A result whose ID has no listed key, a result signed with another collector's key, and a result with no signature are
  refused before anything is stored, and the refusal is recorded with its reason, for example
  `signature does not match the keys registered for network-collector; it matches a key registered for openssl-collector`.
  The ingest does not try the other keys after a failure.
- **In the bound form a signature is always required**, whatever `PQCOTA_REQUIRE_SIGNATURE` says: there is no
  "loaded unchecked" in this form. App declarations (`pqcota-declare-attribution`) and asset declarations
  (`pqcota-declare`) go through the same check; a declaration that fails it stores nothing.
- **Only results that pass the signature check go into the node identity check** in the bound form, so a refused result
  cannot record a node ID collision with the results that were accepted.
- **The form of the value decides the mode.** All entries `<id>:<key>` is the bound form; bare keys are the legacy form,
  which behaves as before (any listed key passes for any collector; app declarations are not checked) and prints a
  warning. Mixing the two, an empty ID or key, a key that is not a 32-byte ed25519 public key, or the same key twice for
  one ID stops `pqcota-ingest` with status 2 before it reads any result; the message names the entry and does not print
  the key. An ID that this version's tools do not write only gives a warning.
- **Rotation and shared keys.** Two keys under one ID is a rotation: either passes, and that ID is still told apart from
  the others. One key under several IDs makes those IDs indistinguishable: a collector holding the key can sign as any
  of them. To check each collector's identity on its own, give each ID its own key.
- **Every collector and both declaration tools sign.** `pqcota-netcap` and `pqcota-jvmscan` (each result), and
  `pqcota-declare` and `pqcota-declare-attribution`, now sign with `PQCOTA_SIGN_KEY`, as `pqcota-nodescan` and
  `pqcota-cngscan` already did. What is signed is unchanged, so their signatures also verify against the legacy list.
- **`pqcota-ingest -verify-keys <results-dir>`**, a check for the move. It stores nothing and does not apply the
  registration list. For each result it prints the collector ID, whether it is signed, the fingerprint of the key that
  matched, and the verdict; it exits 1 if any result would be refused. The fingerprint shows which key signed. Whether
  that key was deployed for that collector ID is for your own deployment record to say, and a key is removed when the
  record shows no collector holds it, not because it is missing from the table.
- **`pqcota-keygen -collector <id>`** prints the verify line in the bound form. Without the flag the output is the same as
  before.
- The steps for moving an existing deployment, rotation, and what the bound form does and does not cover are in
  [environment variables](docs/environment-variables.md#binding-keys-to-collector-ids).
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`). `govulncheck`
  found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing): the checksums of all seven files in `SHA256SUMS` match; the manifest
  matched the downloaded assets; all 46 programs are built with Go 1.26.11, show the pqcota modules at v0.15.0 with `h1:`
  hashes and no `replace`, and `govulncheck -mode=binary` found no vulnerabilities in any of them; `collector.jar` carries
  v0.15.0 and the pqcota-discovery tag commit; the commits in the manifest equal the `v0.15.0` tag commits of the five
  repositories; rebuilding the tag gave the same SHA-256 for all 46 programs. All 54 files passed attestation verification
  against the repository, the release workflow, `refs/tags/v0.15.0` and the tag's commit taken from the tag, and a copy
  changed by one byte, another tag or another commit was rejected. The end-to-end run with the released programs passed
  all ten checks, including a refused result that names an accepted node with another machine fingerprint: only the
  accepted result was stored, the refused one left a single signature refusal and no node identity conflict.
- **Tests.** Unit tests cover:
  - with one key listed only for `openssl-collector`, a result signed with it as `openssl-collector` is stored, and the
    same key as `network-collector` is refused before any snapshot;
  - an unsigned result is refused with `PQCOTA_REQUIRE_SIGNATURE` unset, and declarations that fail store nothing;
  - a refused result leaves no node identity conflict;
  - the legacy and bound forms are compared on the same input;
  - configuration errors stop the command before any result is read.

  A cross-stage test builds netcap, jvmscan and both declaration tools, loads their signed output with a key per ID,
  refuses a jvm result relabelled as `network-collector`, and shows that the same relabelling passes when one key is
  listed under both IDs. An end-to-end run on Linux with the real collectors and Postgres passed all nine checks.

### Fixed

- **A collector given a key it could not sign with still emitted the result, unsigned.** `pqcota-nodescan` and
  `pqcota-cngscan` printed a warning and went on; a private key of the wrong length (a public key pasted by mistake)
  made them crash instead. This was so from v0.1.0 (cngscan from v0.6.0). An unsigned result was then refused or
  counted as unchecked at the centre, without the cause being visible there. Now every tool that signs stops with an
  error when `PQCOTA_SIGN_KEY` is set but cannot sign, and a key of the wrong length is an error, not a crash.

### Compatibility

- No change to the contract, the ruleset version or the database schema. Snapshots and records written by v0.14.0 are
  read as before.
- With `PQCOTA_VERIFY_KEY` in the old form the ingest verifies as in v0.14.0, and now prints a warning. `sign.VerifyFrom` is kept; it now calls
  `sign.VerifyBound`, which takes several keys per ID.
- A collector that is set up with `PQCOTA_SIGN_KEY` and used to emit unsigned results because the key was broken now
  exits with an error. Fix the key.

### Known limitations

- **The node is not bound to the key yet.** A result signed with a key listed for its collector ID passes this check
  whatever node it names; the registration list and the machine fingerprint check are separate.
- **A key listed under several IDs does not tell those IDs apart** (above).
- **`pqcota-cbom-ingest` does not check signatures.** It takes CycloneDX from your own CI, not collector results, and
  `PQCOTA_VERIFY_KEY` does not apply to it.
- The legacy key list is kept in this release, with a warning. Whether to remove it is decided later.
- The other limitations of v0.14.0 are unchanged.

---

## v0.14.0 — Releases say which version and commit they were built from, and can be checked file by file (2026-11-12)

**Goal** — make a released program show what it was built from, and let anyone check a single file against the release and
its origin. Until now every program's build information showed the pqcota modules as `(devel)` pointing at a local folder,
`collector.jar` carried no version, and `SHA256SUMS` covered only the archives, with nothing to show who built them. **The
contract, the ruleset and the database schema are unchanged, and so is what the programs do.** What changed is how the
release is built and what it publishes: the release workflow, `collector.jar`'s manifest, and a new release asset.

**Upgrade all five repositories together, as before.** The programs behave as in v0.13.1; replace them when you want
programs you can check.

### Built

- **Programs carry their module versions.** The release builds the five modules from their tags instead of from folders side
  by side, so `go version -m` on a released program shows each pqcota module at the release version with its content hash
  (`h1:`), for example `dep github.com/randyinthedev-hash/pqcota-common v0.14.0 h1:…`, and no `=> ../… (devel)` line. A
  program does not carry its source commit; the release manifest lists each repository's tag commit. Programs you build
  yourself from the five repositories side by side still show `(devel)`.
- **`collector.jar` carries its version and commit** in its manifest: `Implementation-Version`, `X-Pqcota-Commit` (the
  pqcota-discovery commit) and `X-Pqcota-Dirty`.
- **A per-file SHA-256 manifest**, `pqcota-release-manifest.json`, is a new release asset. It lists every file inside every
  bundle with its SHA-256 and the versions and hashes from its build information, `collector.jar` with the values of its
  manifest, and the tag commit of each repository. The commits come from the module origin of each tag and must equal the
  commits the workflow checked out; when they cannot be confirmed, the release stops. `SHA256SUMS` now also covers the
  manifest.
- **GitHub build provenance attestations** for every asset and every program inside the bundles, signed by the release
  workflow. `gh attestation verify` checks a file against the repository, the release workflow, the tag and the tag's commit.
  The [build guide](docs/build.md#check-what-you-downloaded) gives the three checks (asset checksums, files inside the
  bundles, origin) and how to read a program's version.
- **Tried first as a pre-release** (`v0.14.0-rc.1`, marked as a pre-release): the downloaded assets matched their checksums
  and the manifest; rebuilding the tag gave the same SHA-256 for all 46 programs; all 54 files (8 assets and 46 programs)
  passed attestation verification against the pre-release tag and its commit, and a copy changed by one byte, another tag
  or another commit was rejected.
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`). `govulncheck`
  found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing): the checksums of all seven files in `SHA256SUMS` match; the manifest
  matched the downloaded assets; all 46 programs are built with Go 1.26.11, show the pqcota modules at v0.14.0 with `h1:`
  hashes and no `replace`, and `govulncheck -mode=binary` found no vulnerabilities in any of them; the commits in the
  manifest equal the `v0.14.0` tag commits of the five repositories; rebuilding the tag gave the same SHA-256 for all 46
  programs. All 54 files passed attestation verification against the repository, the release workflow, `refs/tags/v0.14.0`
  and the tag's commit taken from the tag, and a copy changed by one byte, the pre-release tag or another commit was
  rejected.

### Known limitations

- **The attestations are checked through GitHub.** Checking them needs `gh` (or another Sigstore client) and network
  access; a system without network access is checked from a machine that has it. A signature that can be checked offline
  is on the roadmap.
- **`collector.jar` is not byte-for-byte reproducible** across Java versions; its version and commit are in its manifest,
  and its SHA-256 is in the release manifest and `SHA256SUMS`.
- Installing a command with `go install …@v0.14.0` still does not work, because the repositories' `go.mod` files keep
  `replace` lines for the local build. Use the release assets, or build from the five repositories side by side.
- The other limitations of v0.13.1 are unchanged.

---

## v0.13.1 — The latest snapshot of a node is the last state loaded (2026-11-12)

**Goal** — fix which snapshot counts as a node's latest. A state seen before reuses its earlier snapshot, so the snapshot
with the highest sequence number is not always the state that was loaded last. **The contract, the ruleset and the
database schema are unchanged.** The change is in the history of `pqcota-inventory`, so every program that reads a node's
latest snapshot changes with it: `pqcota-ingest` (its summary), `pqcota-inventory`, `pqcota-prune` and `pqcota-provision`.
The collectors are unchanged.

**Upgrade all five repositories together, as before.** **Upgrade every controller tool that loads into or prunes the same
PostgreSQL history at the same time** (`pqcota-ingest`, `pqcota-cbom-ingest` and `pqcota-prune`): the per-node lock only
works when both the loader and the prune tool take it, so an older loader or prune tool on the same history can still race
with the new ones. The collectors on the nodes can stay at v0.13.0.

### Fixed

- **A state that came back was not shown as the current one.** When a node's content went A → B → A, the third load
  reused the earlier snapshot A, as intended, but the latest snapshot stayed B, the one with the highest sequence number.
  *Which version it entered in:* v0.1.0. *What came out wrong:* reproduced on v0.13.0 with real collector output. After the
  third load, the load summary and the inventory view showed B, and `pqcota-provision` wrote B's app keys into the
  provisioning record. Now a node's latest snapshot is the one its most recent observation record points to, and
  `pqcota-inventory -history` marks that row `← current (last ingested)`.
- **The retention policy could delete the current state.** "The latest is untouchable" protected the snapshot with the
  highest sequence number. *Which version it entered in:* v0.1.0. *What came out wrong:* in the same reproduction,
  `pqcota-prune -keep-last 1 -apply` after A → B → A deleted A, the state just loaded, and kept B. Now the latest snapshot
  and the newest change point are both kept.
- **A load and a prune of the same node were not coordinated.** A prune that decided while a load was reusing an older
  snapshot could delete that snapshot, so the newest observation record pointed at nothing. *Which version it entered in:*
  v0.1.0. *What came out wrong:* not seen in a real run; a test that runs loads and prunes of one node at the same time
  failed in every run without the change. Now a load and a prune of a node take the same lock in Postgres, and the latest
  snapshot is chosen and read in one SQL statement, so a read during a load and a prune returns the state of one moment.

### Compatibility

- **History without observation records** keeps working as before: when a node has no observation record, when a snapshot
  was written after its newest observation record, or when that record's snapshot is gone, the newest snapshot is the
  latest.
- **No migration.** Existing histories are read with the new rule as they are. A node whose content came back reads as its
  last loaded state on the first run of the new version.
- The in-memory store (tests and single runs) follows the same rules: it reuses a snapshot from anywhere in the history,
  as the Postgres store always did.

### Built

- **The same tests on both stores.** A → B → A leaves two snapshots and three observation records, the latest is A, and
  `keep-last 1` keeps A and B, on the in-memory store and on Postgres.
- **Postgres only:** the three cases of history without observation records above; twenty rounds of two loads and a prune
  of one node at the same time, after which the newest observation record always points at a stored snapshot; and readers
  calling the latest snapshot about 50,000 times per run while a writer loads a new state and prunes 150 times, with no empty
  result. A two-statement read (choose, then read), tried during development and never published, showed no empty result in
  this test either; it failed only when a 1 ms delay was put between the two statements. So the read race was reproduced
  only under that condition.
- **Across the stages.** After A → B → A, a provisioning record takes its before state and app keys from A.
- **The reproduction above** on v0.13.0 and on this version: v0.13.0 shows B in the load summary, the view and the
  provisioning record, and pruning deletes A; this version shows A everywhere and pruning keeps A and B.
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`). `govulncheck`
  found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing): the checksums of the five bundles and `collector.jar` match `SHA256SUMS`;
  all 46 programs are built with Go 1.26.11, and `govulncheck -mode=binary` found no vulnerabilities in any of them. Their
  build information declares the pqcota modules at v0.13.1, but each of those modules points through `replace` to a local
  source directory (`(devel)`), and none of the 46 programs carries VCS information, so the build information alone does
  not show which commit was built. With the published controller tools, the A → B → A reproduction showed A in the load
  summary, the view and the provisioning record, and `keep-last 1` kept A and B.

### Known limitations

- The limitations of v0.13.0 are unchanged.

---

## v0.13.0 — One app key rule for every runtime, and edges attributed per connection (2026-11-12)

**Goal** — make an app key mean the same thing for every runtime, and give each observed connection to the application
that opened it. OpenSSL findings and network edges now choose the app key with the rule Java deployments have used since
v0.12.0. Network edges are attributed **per connection**, not per destination, and `observed_count` now counts
**distinct connection tuples**. **The contract fields are unchanged**; only their descriptions changed. **The ruleset is still
`pqcota-enrich/v4`.** Programs that changed: `pqcota-nodescan` (the OpenSSL app keys), `pqcota-netcap` (how edges are
attributed and counted) and `pqcota-inventory` (the diff now lists edges).

**Upgrade all five repositories together, as before,** and replace `pqcota-nodescan` and `pqcota-netcap` on the nodes.

### Fixed

- **The user services of one account shared one app key.** The app key of OpenSSL findings and network edges took the
  first `.service` or `.scope` in the process's cgroup path. For a user service that is the user manager,
  `user@<uid>.service`, so every user service of that account had the same key, and PID 1 had `init.scope`.
  *Which version it entered in:* v0.1.0. *What came out wrong:* reproduced on v0.12.0 with two user services of one
  account, `libssl.so.3` listed `user@1001.service` once instead of the two services. Now the key is the last `.service`
  in the path, a user service is named `user@<uid>.service/<unit>` (`app_key_kind: systemd-user-unit`), and a `.scope` is
  never used; a process without a service falls back to its executable path.
- **Services that talked to the same destination became one edge.** An edge's application was looked up by the
  destination address and port only, so the sockets of every application connected there were gathered. When they all had
  the same key the edge took it; when the keys differed the edge was left without an application. *Which version it
  entered in:* v0.3.0. *What came out wrong:* in the same reproduction, the connections of both services were one edge
  under `user@1001.service`. Now each connection is matched to its own socket by both endpoints (local and remote address
  and port), and the edges are grouped by the application found. The source port is used only for that lookup; it is not
  part of the edge, so a service that reconnects stays one edge.

### Edge attribution: what the diff shows

- **When attribution changes an edge's app key, the edge has a new id.** The diff lists the old edge under
  `edges removed` and the new ones under `edges added`. In the reproduction, the one v0.12.0 edge was replaced by three:
  `svc-a`, `svc-b`, and an edge whose application was not identified.
- **A connection whose application cannot be identified is still kept.** If its socket was already closed when it was
  looked up, or the socket is held by processes of different applications, the connection is counted on an edge with an
  empty app key. The completeness note gives the reason, and the diff writes it as `(app not identified)`. It is never
  given to another service talking to the same destination.
- The ruleset did not change, so **the diff shows no ruleset warning** for this. A diff across the upgrade of the
  collectors can mix in the effect of the attribution change: removed and added edges there are not, by themselves,
  applications that stopped or started talking.

### `observed_count`: what it counts

- **`observed_count` is now the number of distinct connection tuples whose handshake the capture observed** in its window
  for that edge. A tuple is both addresses and ports and the protocol; the observations of one tuple are counted once, so a
  tuple reused within the window is not counted as another connection. Up to v0.12.0 it counted handshake messages, so one
  connection added several. *Which version it entered in:* v0.1.0.
- **This shows in the diff differently from the attribution change.** An edge whose id stays the same can show a different
  count, under `edges changed` (`×N → ×M`). In the reproduction, eight connections were counted as `×23` by v0.12.0
  (handshake messages) and as `2 + 5 + 1` by this version (connections in the window).
- **So the counts before and after the upgrade cannot be compared.** A lower count after the upgrade does not mean that
  traffic went down.

### Source evidence: checked with real tool output

- The standard source location fields (`evidence.occurrences`) were checked against the real output of CBOMkit
  `cbomkit-action` v2.3.0 for a Java 21 example and a Python 3.13 example (`pyca/cryptography`), and of CryptoScan 1.5.0
  for a C example (OpenSSL 3 EVP). All were read without a preset, and the location chosen in a plan stayed the same
  reference through approval and into the generation record. The versions, what each tool did not report in these runs,
  and the C++ case (not checked) are in the
  [inventory command reference](https://github.com/randyinthedev-hash/pqcota-inventory/blob/main/cmd/README.md).

### Compatibility

- **The first snapshot after you replace `pqcota-nodescan` and `pqcota-netcap`** shows OpenSSL findings as `changed` (same
  ids, new app keys) and edges as removed and added, as described above. OpenSSL finding ids do not include the app key,
  so the number of findings and their ids stay the same.
- **Anything that refers to a user service by the app key `user@<uid>.service`** (a rule or a report kept outside
  pqcota) no longer matches it. The key is now `user@<uid>.service/<unit>`.
- Results from older collectors are read as before; nothing in the core changed how they are normalized.

### Built

- **A reproduction with fixed connection counts**, in one container, v0.12.0 first and then this version: three user
  services of one account connect to the same destination, one holding 2 connections, one 5, and one opening a single
  connection and closing it at once. This version reported `×2`, `×5` and one connection whose application was not
  identified, both in the collector output and in the stored result. For the third service the run confirmed that its
  handshake was captured (the collector named its source port) and that its socket had closed before the lookup.
- **Unit tests** for the cases the reproduction does not produce: a socket held by processes of two different services is
  left unattributed, a socket inherited by a child process keeps the parent's key, IPv4 connections on dual-stack sockets
  are found, and a socket opened after the process scan was cached is found by scanning again.
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`). `govulncheck`
  found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing): the checksums of the five bundles and `collector.jar` match `SHA256SUMS`;
  all 46 programs are built with Go 1.26.11, and `govulncheck -mode=binary` found no vulnerabilities in any of them.
  Their build information declares the pqcota modules at v0.13.0, but each of those modules points through `replace` to a
  local source directory (`(devel)`), and none of the 46 programs carries VCS information. The build information alone
  therefore does not show which commit was built. With the published `pqcota-nodescan`, `pqcota-netcap` and `pqcota-ingest`, the
  reproduction above reported `×2`, `×5` and one connection whose application was not identified, in the collector output
  and in the stored result, and `libssl.so.3` kept the two services as separate app keys.

### Known limitations

- **A socket held by processes of different applications** is left unattributed. This case was checked only in unit
  tests, not on a real system.
- **Short connections are still often unidentified.** The application is looked up after the observation window ends,
  so a connection that closed before then is counted without an application.
- The other limitations of v0.12.0 are unchanged.

---

## v0.12.0 — JCA deployment identity and JVM configuration variants (2026-11-12)

**Goal** — fix how Java runtimes are identified. Until now each JVM's asset was named after a short label of what it runs,
so two JVMs that shared the label became one asset, and one of them was lost. Now the JVMs that run the same application
form one **deployment**, which is one asset, and each JVM of it is kept inside that asset. **The contract changed by
additive fields** (`JcaAxes.instances`, `app_key_kind`, `observation_scope`, and the new messages `JcaInstance` and
`JcaModeCount`). **The ruleset is now `pqcota-enrich/v4`.** Programs that changed: `pqcota-jvmscan` (its output),
`pqcota-ingest` and the other programs that normalize (the new identity), `pqcota-inventory` (it shows the variants), and
`pqcota-provision` (when it records a before state).

**Upgrade all five repositories together, as before,** and replace `pqcota-jvmscan` on the nodes.

### Fixed

- **Two JVMs with the same name became one finding, and one of them was lost.** The asset name kept only the file name of
  `-jar`, so `/opt/a/app.jar` and `/opt/b/app.jar` were one asset, and two JVMs started from the same source with different
  settings were one asset too. *Which version it entered in:* v0.1.0. *What came out wrong:* reproduced with four real JVMs on
  v0.10.7, they became two findings, and a JVM without Bouncy Castle was not in the inventory. Now JARs with the same file name
  run from different paths stay separate findings, and when one deployment is observed with different provider chains, each
  chain is kept as its own variant. The same four JVMs are now three deployments, and the one that runs a source file with two
  settings keeps both chains.
- **Static fallback results are now reported as `static`.** When attach was not possible and the collector read `java.security`
  instead, it wrote `registration_mode: dynamic`.

### Deployments and variants

- **The deployment key** is chosen in this order: the systemd service (a system service by its unit name, a user service as
  `user@<uid>.service/<unit>`; a `.scope` is never used), the absolute path of `-jar`, the module of `-m`, the main class with
  its class path, the source file, and `JAVA_HOME`. The finding says which one was used (`app_key_kind`). A relative `-jar`
  whose working directory cannot be read keeps only the file name and is marked `jar-name`: JVMs with the same file name in
  different directories then still fall into one deployment, but none of them is dropped.
- **Variants.** JVMs of one deployment with the same `JAVA_HOME`, the same `-Djava.security.properties` setting and the same
  observed provider chain form one variant. **A variant's `count` is the number of JVMs in that variant**, and the deployment's
  JVMs are the sum of the counts. For example, a service with two JVMs, scanned with `--pid` so that only one was observed,
  has two variants with `count` 1 each: the observed one and the one without a chain. Two JVMs observed with the same chain
  are one variant with `count` 2. Each variant also counts how its JVMs were read (attach or static fallback).
- **One value per finding is kept only when it is one fact.** When the variants differ, the finding's `provider_set` is empty
  and its `pqc_readiness` and `fips_validation` read `varies (N variants)`; the values of each variant are in `instances`.
  Nothing is folded into a single worst value. An empty `provider_set` therefore has two meanings: with `instances`, the JVMs
  differ or some were not observed; without, the chain was not observed.
- **`pqcota-jvmscan --pid`** observes only the selected JVM. Its result is marked `observation_scope: selected-pid`, and the
  other JVMs found in the same deployment are kept as variants without a chain.
- `pqcota-inventory` shows the variants in the detail and the diff, so a change in a variant's `count`, or in how its JVMs were
  read, appears as `changed`.

### Provisioning records

- A deployment's provider chain is recorded as the before state **only when it stands for the whole deployment**: every JVM
  observed, with one chain. When the JVMs differ, some were not observed, or the result came from `--pid`, the record keeps no
  chain, its note says why (`before not captured: …`), and the summary counts it in `before not captured`. Generation goes on.

### Compatibility

- **Older inputs keep their ids.** Results from collectors before v0.12.0 are normalized with the old rule: their finding ids
  and fingerprints are the same as in v0.11.0 (checked against v0.11.0 with a real collector output).
- **The first snapshot after you replace `pqcota-jvmscan`** has new ids for Java assets. Its diff against the last v0.11.0
  snapshot shows the old assets as removed and the deployments as added, with the ruleset warning. That is the identity change,
  not applications removed or added.
- **Upgrade the tools that read the same database before v0.12.0 writes new snapshots.** v0.11.0 `pqcota-inventory` cannot open
  the history of a node once it holds a new snapshot (`unknown field "instances"`).
- **v0.11.0 `pqcota-provision --dsn` can write the playbook to stdout and then fail with exit 1** on such a database, without
  writing a record. In automation, apply a playbook only after checking that the exit status is 0.
- `pqcota-records` from v0.11.0 reads the new records, including the new `before not captured` notes.

### Built

- **Tests across the stages.** The collector's output is carried through normalization and into a provisioning record on a
  real Postgres.
- **A full scan, a `--pid` scan and a full scan of the same deployment** keep one finding id, show two changes, and fill the
  before state again at the end.
- **Real JVMs.** The four-JVM reproduction above, and two users each running `foo.service` as a user service, which stay two
  deployments with two finding ids.
- **Go toolchain.** The published programs are built with Go 1.26.11 (the `toolchain` line in `go.mod`). `govulncheck` found no vulnerabilities in the five repositories.
- **Release assets** (checked after publishing): the checksums of all six files match `SHA256SUMS`; all 46 programs are built with Go 1.26.11, and `govulncheck -mode=binary` found no vulnerabilities in any of them. Their build information declares the pqcota modules at v0.12.0, but each of those modules points through `replace` to a local source directory (`(devel)`), and none of the 46 programs carries VCS information. The build information alone therefore does not show which commit was built (corrected after the v0.13.0 asset check). The published `pqcota-jvmscan` with `collector.jar` reported two JVMs of one `-jar` path as one deployment (one variant, `count` 2) and a JAR with the same file name in another directory as a separate deployment.

### Known limitations

- **A weak `jar-name` key can still group JVMs.** When the working directory of a relative `-jar` cannot be read, only the file
  name is kept, and JVMs with that file name in different directories fall into one deployment. There, JVMs whose variant key
  is also the same are added to one variant's `count`; only JVMs whose variant key differs show as separate variants.
  An absolute `-jar` path, or a relative one whose working directory is readable, stays separate.
- The app key of OpenSSL findings and network edges is unchanged: on a desktop session it can still group processes under
  `user@<uid>.service`. See the roadmap.
- On Windows the command line is not read, so the deployment key falls back to `JAVA_HOME` (a weak key), as before.
- The other limitations of v0.11.0 are unchanged.

---

## v0.11.0 — CBOM source evidence and approved migration guides (2026-11-11)

An external CycloneDX CBOM can now be kept as **source evidence**: the crypto items it reports and the source locations it gives, for
review, without turning it into a runtime snapshot. A plan's action can point at that evidence and at the migration guide its author chose,
and **the approval signature covers both the source evidence and the chosen guide**: changing either, or moving it to another action,
invalidates the approval. The generated playbook shows the reported locations and the approved guide.

**Upgrade all five repositories together, as before.** One release is five tags.

### Source evidence
- `pqcota-cbom-ingest <cbom> [node] --source-evidence [--preset <id>] [--source-map <file>] [--dry-run] [--json]` stores the CBOM as
  received, the mapping files used, the conversion and a receipt, in one transaction for the organization. No snapshot is created, so the
  runtime view, the history and the provisioning before-capture do not change. Read it back with the new command `pqcota-source-evidence`
  (list, detail, `--input`/`--map` export, `--presets`).
- The standard `evidence.occurrences` are always read. For tools that put locations in `properties`, a mapping file
  (`pqcota-source-map/v1`) says where to read them; two presets come built in (`cdxgen-dotnet-sourcelocation@1`,
  `dosai-cyclonedx-location@1`), each checked only against the tool version it names.
- A location is shown as a **reported location for review**. Its kind (call, declaration, comment) is not supplied, and numbers are
  turned into 1-based values only when the counting base is known.
- Limits: the CBOM at most 32 MiB (exit 1 over it), a mapping file at most 256 KiB (exit 2). A mapping you name must convert without
  errors, or nothing is stored.

### Plans: source evidence and an approved guide on an action
- `RemediationAction.source_evidence` points at stored evidence (conversion, item, optionally one location, the CBOM's hash). An action
  based only on source evidence is accepted for `APP_RECONFIG` and `REBUILD` only, and all of its references must resolve before it is
  approved and again before anything is generated.
- `RemediationAction.guide` names the guide the author chose, by id, revision and the sha256 of its manifest and body, with the purpose and
  conditions the author confirmed and which evidence it was chosen for. Guides are compared by hash with a local, versioned catalog
  (`--guide-dir`; the pqcota catalog is `docs/guides/catalog/`). Nothing is fetched from a URL and another revision is never used instead.
- `pqcota-approve --review` prints what would be approved, including **the full text of each verified guide body**, without signing.
  A plan with a guide is signed only when every guide matches the catalog and the evidence it was chosen for resolves.
- `pqcota-provision` writes the reported locations and the guide into the playbook as comments. **It says `approved guide` only when the
  run verified the approval signatures**; with `--allow-unverified-approvals` the same guide is shown as named in the plan, not approved.

### Getting the guide catalog
The controller bundle holds the CLIs only. Take the catalog from the `v0.11.0` source and point `--guide-dir` at it:

```bash
curl -L https://github.com/randyinthedev-hash/pqcota/archive/refs/tags/v0.11.0.tar.gz | tar -xz pqcota-0.11.0/docs/guides/catalog
pqcota-approve --review --guide-dir pqcota-0.11.0/docs/guides/catalog plan.json
```

The tools compare the catalog with the hashes in the plan, so a wrong or changed copy is refused rather than used.

### Compatibility
- **Plans without the new fields** keep the same canonical form; existing approvals stay valid (frozen by tests).
- **Plans with the new fields** are refused by the v0.10.7 `pqcota-approve` and `pqcota-provision` at parse time (`unknown field`), before
  any signature check. A consumer that drops unknown fields fails the signature check instead — but only if it actually verifies the
  approval signatures.
- **Records**: `ProvisioningRecord` gains `source_evidence_resolutions` and `guide_resolution`. The v0.10.7 `pqcota-records` fails
  when the records it lists include a row with `sourceEvidenceResolutions` or `guideResolution`; rows without them still read.
  **Upgrade the tools that read records from the same database before v0.11.0 writes new records.**
- **Action ids must be non-empty and unique in the whole plan.** A plan that breaks this is refused at approval and at generation.
  Before, two actions sharing an id silently dropped the second action's config from the playbook while the run reported success. To fix
  such a plan: give every action a unique id, check the activation hooks that refer to the config paths built from those ids
  (`openssl-pqc.<id>.cnf` and the like), and approve the plan again — changing an id changes the canonical form, so the old approval no
  longer holds.
- `pqcota-cbom-ingest`: any option now routes to the source evidence path, and an unknown option exits with 2 instead of falling back to
  writing a snapshot. A file name that starts with `-` needs a path, such as `./-name.json`.
- `pqcota-approve` now prints a summary of what it signs on stderr.
- CBOM ingest records the `specVersion` the document declares (1.6 or 1.7); it used to record 1.6 for both.
- Before this release, `main` changed how a conversion's id is computed. A database that stored source evidence with the ingest CLI from
  before that change keeps those results under the old ids; receiving the same input again adds a result under the new id.

### Built

- **The published programs are built with Go 1.26.11** (the `toolchain` line in `go.mod`). Go 1.26.11 fixes GO-2026-6859 in `net/http`, where an HTTP/1 server could crash on a header race in `MaxBytesReader`. With Go 1.26.10, `govulncheck` reported it in all five repositories.

### Known limitations

- The guide catalog has one guide, in English. Choosing a guide is the plan author's decision; pqcota does not suggest one.
- The limitations of v0.10.7 are unchanged.

---

## v0.10.7 — A security fix for plan approvals, and nodes with several JVMs can be ingested (2026-11-10)

**Goal** — fix three defects. One is a security defect in plan approvals. **No contract changed** and the ruleset stays `pqcota-enrich/v3`. Programs that changed: `pqcota-approve` and `pqcota-provision` (approval signing and checking), `pqcota-records` (how it prints an empty before state), and `pqcota-jvmscan` (its output format). `collector.jar` did not change.

**Upgrade all five repositories together, as before.** One release is five tags. Replace `pqcota-jvmscan` on the nodes as well.

### Security

- **An approval signature could pass on a different plan.** The canonical form that approvals sign separated fields with a NUL byte and no length, and no field was checked for NUL. So two different plans could have the same canonical form, for example `provider_choice="BC\u0000X"` with `config_artifact="Y"`, and `provider_choice="BC"` with `config_artifact="X\u0000Y"`. *Which version it entered in:* v0.7.0, the release that added approval signatures. *What came out wrong:* reproduced on v0.10.6, an approval made with `pqcota-approve` for one plan was accepted by `pqcota-provision` on the other, and the two plans generated different playbooks. The playbooks were not applied to a node. Now a plan with a NUL character in any string is refused when it is signed, when its approvals are checked, and when it is judged as grounds for provisioning, also with `--allow-unverified-approvals`. When the check fails, no approval on that plan counts as verified.
- **Plans without a NUL character are not affected.** Their canonical form is byte for byte the same, and their existing approvals stay valid. A plan that contains a NUL character must be corrected and approved again.

### Fixed

- **`pqcota-jvmscan` wrote several results over many lines.** On the attach path it meant to write one result per line, but the JSON encoder turns on multi-line output whenever an indent is set. *Which version it entered in:* v0.1.0. *What came out wrong:* on a node with two or more running JVMs, `pqcota-ingest` could not read the file line by line and refused **the whole ingest request, every node in it** (`refusing to ingest a partial set`); the inventory kept showing the state from before. With one JVM the whole file read as one object, so it did not show. It was not a silent loss: the ingest ended in failure. The ingester's input format did not change.
- **`pqcota-provision --dsn` recorded the before state of the whole node, not of the action's finding.** *Which version it entered in:* v0.1.0. *What came out wrong:* with several JVMs on a node, the record's `before.provider_chain` was the chains of every JVM joined into one list (reproduced: 25 entries where the action's finding had 13), and `before.modules` held every module on the node. The rollback path in this repository does not use these values; what was wrong is the accuracy of the record. Whether a consumer outside this repository reads them was not checked. Now the before state comes from the action's finding only, looked up in the target node's latest snapshot. If the finding is not there, the before state is left empty and nothing else is put in its place: a warning is printed, the record's note says so, the summary line counts it (`before not captured N`), and `pqcota-records` prints the empty before state as nothing captured. An empty before state is not evidence that the app has no crypto configuration.

### Built

- **Tests.** A plan without NUL keeps the canonical form and the approval that v0.10.6 produced (fixed values); a NUL in each of the 23 string positions of the current contract is refused both when signing and when checking; the reproduced pair is refused, with and without `--allow-unverified-approvals`, and produces no output; the collector's output with several results is read by the ingester, and a damaged line still refuses the whole request; the record captures only the action's finding, and says so when it cannot. The string check walks every string field of the plan, so a new string field is covered; if the canonical form ever takes a value that is not a string, or changes its layout, the check and its tests have to be revisited with it.

### Known limitations

- **Two JVMs with the same name still become one finding.** With the output fixed, nodes with several JVMs now ingest, and the identity defect that the refusal used to hide becomes visible: two JARs with the same file name in different directories, or the same source file started with different settings, become one finding that keeps the most recent result. Reproduced: four JVMs became two findings, and a JVM without Bouncy Castle was not in the inventory. The completeness note says that one collector reported different content for one identity; it does not say which JVM was dropped. JCA identity is designed separately.
- The other limitations of v0.10.6 are unchanged.

---

## v0.10.6 — Two installations on one machine stay two assets, and the JCA readiness counts what the providers register (2026-11-05)

**Goal** — fix three defects in how observations are identified and graded, all present since v0.1.0. **The contract changed by one additive field:** `OpensslAxes.path`. **The ruleset is now `pqcota-enrich/v3`**, and some finding ids change with it; read "What changes for a consumer" before upgrading. Programs that changed: `pqcota-jvmscan`, `pqcota-netcap`, `collector.jar`, and every program that normalizes or reads snapshots (`pqcota-ingest`, `pqcota-inventory` and the others built from `pqcota-inventory`).

**Upgrade the five repositories together, and replace the collectors on the nodes.** One release is five tags, as before: `pqcota-common`, `pqcota-inventory`, `pqcota-discovery`, `pqcota-provisioning` and `pqcota` all carry `v0.10.6`. **Back up the database before upgrading** (see below).

### Fixed

- **`pqcota-jvmscan` and `pqcota-netcap` run without a node id attributed the machine to another node.** They used `host://local` instead of the self-id derived from the machine fingerprint, as `pqcota-nodescan` and `pqcota-cngscan` do, and they did not attach the fingerprint to the result. *Which version it entered in:* v0.1.0. *What came out wrong:* on a machine observed this way, the JVM and network results landed under `host://local` while the OpenSSL results landed under the machine's own id, and the ingest's node-id duplicate and collision check skipped those results because they carried no fingerprint. Runs that pass a node id, which the Ansible playbook and the demo do, were not affected. The rule now lives in one place for both collectors.
- **Two OpenSSL libraries with the same file name on one node became one asset.** The finding id was built from the node, the name, the runtime and the fork, not the path, so a system `libssl.so.3` and a `libssl.so.3` bundled with an application got the same id and normalization kept one of them. *Which version it entered in:* v0.1.0. *What came out wrong:* the inventory showed one installation where there were two, and the completeness note gave the cause as "the collectors disagree". The id now includes the library path when the input has one. When one collector reports two different contents for one id, the note now says so without naming a cause.
- **The JCA readiness counted JDK providers by name.** The registry matched `SunJCE` and `SunEC` by name and credited both with ML-KEM and ML-DSA. `SunEC` serves neither in any version; ML-KEM is served by `SunJCE` and ML-DSA by `SUN`, and only in JDK builds that register them. *Which version it entered in:* v0.1.0. *What came out wrong:* a JVM that registers no ML-KEM service, for example Eclipse Temurin 21.0.11, was graded `provider-augmented (SLH-DSA gap)`. `provider-augmented (all standard algorithms)` did not check ML-DSA.

### What changes for a consumer

- **The ruleset is `pqcota-enrich/v3`, and the id of an OpenSSL finding that has a path changes.** Comparing a v2 snapshot with a v3 snapshot can therefore show **removed** and **added** entries that come from the change of identity rule. Do not read them alone as an installation removed or added; a real installation change may have happened in the same period too. Comparing new snapshots one after another, the effect shows once, at the point where the ruleset changed. Comparing against an old v2 baseline, it keeps showing. `pqcota-inventory -diff` warns when the rulesets differ, but that warning does not replace this note.
- The id of a finding without a path (an external CBOM, a re-normalization of old raw results) does not change.
- The first ingest after the ruleset changes creates a new snapshot even if nothing changed on the node. It is a trace of the migration, not a change.
- **An older reader refuses a snapshot that holds the new field.** pqcota stores findings as ProtoJSON, which rejects unknown fields: a v0.10.5 reader fails with `proto: unknown field "path"` on a finding that has a path. A finding without a path still reads.
  - **Upgrading:** upgrade the five repositories together. If one stays on the old version, its reader refuses the newly ingested snapshots.
  - **Downgrading:** a database that has stored findings with `path` can fail in a v0.10.5 reader. To downgrade, restore the backup taken before the upgrade. Restoring loses what was recorded after the backup, so keep that separately.
  - **Downstream:** anything that reads the finding JSON pqcota writes must move to the v0.10.6 contract first.
  - `DiscardUnknown` is not turned on to avoid this. It would drop unknown fields without a mark, and "read" would no longer mean "read all of it".
- **Downstream consumers rebuild their joined identifiers**, as on every ruleset change.
- **The JCA `pqc_readiness` counts the standard PQC services each provider registers.** A JVM whose services were observed and include no standard PQC algorithm is now `none (no standard PQC service observed)`. One that registers ML-KEM and ML-DSA, such as Temurin 21.0.13 (backported) or 24 and later, stays `provider-augmented (SLH-DSA gap)`. Some but not all of the three gives `partial (only … observed)`. `provider-augmented (all standard algorithms)` now needs all three. What is observed is the list of registered services, not that an operation succeeds or that the algorithm is used on the wire. The finding id does not change, only the value, so a comparison with a v2 snapshot shows the JCA finding as **changed** when nothing on the node changed. The snapshot fingerprints (`ContentHash`, `ContentHashV1`) include the readiness and change with it.
- **Upgrade the collectors with the core.** The service list arrives in a new CBOM property, `pqcota:jca.pqc_services`. Results of the jvm collector and `collector.jar` before v0.10.6, and of the static fallback, do not have it; for them the JDK's built-in providers are not counted, so without Bouncy Castle the readiness is `unknown`. The same holds when re-normalizing old raw results. Replace the `collector.jar` deployed on the nodes as well.
- **Observation is judged per provider.** If only some providers in a chain were observed and none could be counted, the readiness is `unknown`, not `none`.
- **Bouncy Castle**, when observed, is counted by the services it registers. When it was not observed, it is counted by the registry as before, without checking its version. The readiness string does not say which of the two it came from.
- **A consumer that filters on the readiness string** must handle the new values `none (…)` and `partial (…)`, and the fact that a JVM with only the JDK's providers now grades differently by build.
- Data made with ruleset v3 from `main` before this release may differ in the JCA readiness; v3 appears in a release for the first time here.

### Built

- **Contract:** `OpensslAxes.path`, the absolute path of the library file. Empty means the input did not know the path; it is not filled in by guess.
- **The jvm collector and `collector.jar`** print, per provider, the registered service names that contain ML-KEM, ML-DSA or SLH-DSA, and the parser carries them as `pqcota:jca.pqc_services`. A provider observed with none is written `SunEC=`; a provider not observed has no key.
- **Dependencies: `golang.org/x/net` v0.60.0 → v0.62.0**, and `x/sys` v0.49.0, `x/text` v0.43.0 and `x/sync` v0.24.0 rise with it, in all five repositories. This is a dependency update, not a fix of a vulnerability the programs reach. v0.62.0 fixes two advisories in `golang.org/x/net/html`, GO-2026-6866 and GO-2026-6860. No pqcota program imports that package, and a source scan finds them only at the level of the required module, not in any imported package. The update is made so that the required version no longer carries a known advisory. The Go toolchain stays at 1.26.10, still the latest 1.26 patch; the `go` line stays at 1.26.4.
- **Tests.** Node-id rule; two OpenSSL installations with one file name; overlap within one collector; findings with and without a path on one node; readiness for observed, partly observed and unobserved chains. The new tests were confirmed to fail on the code before the fix. The JCA change was also run against real JVMs (Eclipse Temurin 21.0.11, 21.0.12, 21.0.13 and 25.0.5; probe, attach, and attach with Bouncy Castle 1.79 registered at run time).

### Known limitations

- **Two JVMs with the same name still become one asset**: the same JAR started from different directories or with different settings, or the same main class. When their contents differ, the completeness note says that one collector reported different content for one identity and that the most recent was kept; it does not name a cause. JCA identity is designed in a later release.
- The readiness was checked on Eclipse Temurin only. Other distributions may have backported at different points and were not checked. Not checked either: Windows, and an end-to-end run through ingest, diff and history.
- `JcaAxes.jdk_version` is still empty.
- `go install` and `go run` with `@v0.10.6` still fail because of the `replace` lines in `go.mod`; importing a package as a library works. See the [build guide](docs/build.md).

---

## v0.10.5 — The published programs are rebuilt with Go 1.26.10 and golang.org/x/net v0.60.0, and `pqcota-provision --dsn` keeps its records in the organization (2026-10-22)

**Goal** — take the vulnerabilities of the Go standard library and of `golang.org/x/net` announced since v0.10.4 out of the published programs, and fix the defects found while preparing the functional test. **No contract changed:** the `.proto` files and the generated code differ from v0.10.4 only in the license header comment. Two programs changed: `pqcota-provision`, in how `--dsn` opens the record store, and `pqcota-netcap`, in the note it prints under `--strict`. Two scripts changed: `examples/provisioning/files/verify-registration.sh` and `demo/scripts/demo.sh`.

**If you run a published program, replace it.** The programs of v0.10.4 were built with Go 1.26.6 and `golang.org/x/net` v0.58.0, and they are not rebuilt. Download the v0.10.5 files, check them against `SHA256SUMS`, and put them where the old ones were. `collector.jar` is Java code and is not a target of this Go fix.

**One release is five tags**, as before: `pqcota-common`, `pqcota-inventory`, `pqcota-discovery`, `pqcota-provisioning` and `pqcota` all carry `v0.10.5`.

### Fixed

- **The published programs contained known vulnerabilities of the Go standard library and of `golang.org/x/net`.** Go 1.26.9 and `golang.org/x/net` v0.60.0 fix them; the advisories were published on 2026-10-08. *Which version it entered in:* not traced. We confirmed it in the files of v0.10.4; the files of earlier releases were not scanned. *What came out wrong:* scanning the 44 executables of v0.10.4 (both Linux architectures and Windows) for the symbols of known vulnerabilities finds 12 advisories in each Linux file and 13 in each Windows file, in `net/http`, `crypto/tls`, `net/textproto`, `html/template` and `os`, some of them also through `golang.org/x/net/http2`. A finding of that kind says the vulnerable code is in the file. It does not say that a path to it exists, and it does not say that anyone can attack the program. A scan of the source finds call paths into seven of them in all five repositories: GO-2026-6603, -6607, -6608, -6611, -6612, -6613 and -6617, in `net/http`, `crypto/tls` and `net/textproto`. We did not assess whether any of them can be reached with what a program is given to read, and the fix does not depend on that.
- **The build moves to Go 1.26.10, the latest patch release.** Go 1.26.10 (2026-10-19) adds a security fix to `crypto/x509`. The Go vulnerability database had no entry for it when we scanned (database of 2026-10-20 00:20 UTC), so no scan above reports it, and we do not say whether the programs use the affected code.
- **`pqcota-provision --dsn` opened the record store without the organization.** It opened the history in `PQCOTA_ORG` but the record store in no organization. *Which version it entered in:* v0.2.0, the release that added organizations. *What came out wrong:* in a deployment that uses organizations, the rollback evidence went to the `default` organization and `pqcota-records` did not find it; with `PQCOTA_REQUIRE_ORG=1` this path did not open. It is the same kind of defect as the one fixed in `pqcota-hosts` and `pqcota-profile` in v0.10.1.
- **`verify-registration.sh` run without arguments failed with no message.** It passed the example plan, which is waiting for approval, to `pqcota-provision` without approving it, and it threw away the error. *Which version it entered in:* v0.8.0, the release in which the example plans became plans that wait for approval. *What came out wrong:* the script ended with exit code 1 and printed nothing. It now creates a key, approves the plan with it and checks the approval with the same key, as `run.sh` does, and it stops with the reason when approval or generation fails.
- **`pqcota-netcap --strict` said it would exit successfully while exiting 1.** When the capture socket could not be opened, the note on stderr was the same with and without `--strict`, so a `--strict` run ended with exit code 1 while saying "that is why this exits successfully … use --strict to fail instead". *Which version it entered in:* v0.1.0 (then in Korean). *What came out wrong:* two runs with the same output and different exit codes could not be told apart from the screen. The gap record on stdout and the exit codes were right. With `--strict` the last line now reads "--strict: exiting 1".
- **The example README called the OpenSSL 3.5 config-only output "one line".** It is a configuration snippet wrapped in the `openssl_init` and `ssl_conf` sections. *Which version it entered in:* not traced.
- **`demo.sh` read the database without the organization.** When the same database held a snapshot of another organization, the demo could pick that snapshot and stop at step 5/6 with "no such snapshot". *Which version it entered in:* v0.2.0, the release that added organizations; the SQL itself dates from v0.1.0.
- **`sha256sum -c SHA256SUMS` in the release body and the roadmap lacked `--ignore-missing`.** For someone who downloaded one file, it reported every other file as missing and failed. *Which version it entered in:* v0.1.0. The bodies of releases already published are not edited.
- **Documents corrected.** Sentences that did not match the code and wording that could be read as denying what the program does were rewritten in the five repositories: 35 review items, addressed in the English and Korean documents. *Which version it entered in:* differs per item, not traced.
- **The license guide stated legal conclusions.** Sentences such as "GPL copyleft contagion is blocked structurally" now state the technical separation, and what needs a separate legal review is listed apart from it, in `pqcota` and `pqcota-common`, English and Korean. *Which version it entered in:* not traced.

### Built

- **Copyright and license notices.** Source files carry an SPDX header, and each repository has `AUTHORS`, `REUSE.toml`, `LICENSES/Apache-2.0.txt` and a copyright line in its README. The repositories follow REUSE 3.3.
- **Tests.** The approval signature is checked against a registered key; a plan with a valid and an invalid signature is rejected; `PQCOTA_REQUIRE_APPROVAL` does not change the exit code, stdout or stderr; the `--dsn` path runs when `PQCOTA_TEST_DSN` is set.
- **`go.mod` of each repository now has `toolchain go1.26.10`**, and `golang.org/x/net` is v0.60.0; `x/sys`, `x/sync` and `x/text` rise with it. The `go` line stays at 1.26.4. gRPC stays at 1.83.2 and protobuf at 1.36.11; no advisory is published for them.
- **The demo image builds with Go 1.26.10**, both the builder stage and the controller.

### How to check a file

`go version -m <file>` prints the Go version and the module versions a program was built with, and `govulncheck -mode=binary <file>` scans it for known vulnerabilities.

### Known limitations (unchanged)

- The files attached to earlier releases are not rebuilt. They stay as they were built.
- `go install` and `go run` with `@v0.10.5` still fail because of the `replace` lines in `go.mod`; importing a package as a library works. See the [build guide](docs/build.md).
- The limitations of v0.10.3 about Korean search and the limitations of v0.10.1 about `PQCOTA_AUTO_DDL=0` and a non-positive observation window are unchanged.

---

## v0.10.4 — The published programs are rebuilt with Go 1.26.6 and gRPC 1.83.2 (2026-10-02)

**Goal** — take the known vulnerabilities of the Go standard library and of gRPC out of the published programs. **No program code and no contract changed.** The commands, the `.proto` files and the generated code are the same as in v0.10.3; the one Go file edited is the documentation check `tools/checkdocs`, which is not shipped. What changed is the toolchain the programs are built with and the version of one library; the documents state the new release number.

**If you run a published program, replace it.** The programs of v0.10.0 to v0.10.3 were built with Go 1.26.4 and gRPC 1.82.1, and they are not rebuilt; neither are those of earlier releases. Download the v0.10.4 files, check them against `SHA256SUMS`, and put them where the old ones were. `collector.jar` is Java code and is not a target of this Go and gRPC fix.

**One release is five tags**, as before: `pqcota-common`, `pqcota-inventory`, `pqcota-discovery`, `pqcota-provisioning` and `pqcota` all carry `v0.10.4`.

### Fixed

- **The published programs contained known vulnerabilities of the Go standard library.** Built with Go 1.26.4, they carried the code of ten advisories in `crypto/tls`, `encoding/asn1`, `encoding/xml`, `net`, `net/http`, `net/url`, `html/template` and `os`. Go 1.26.5 fixes two of them and Go 1.26.6 fixes the other eight; a standard-library fix reaches a program only when the program is rebuilt, so updating a module does not remove it. *Which version it entered in:* every release built with a Go older than the fixing version. v0.10.0 to v0.10.3 were all built with Go 1.26.4; earlier releases come from before the repository was split and were not examined here. *What came out wrong:* scanning the 23 executables of v0.10.3 for the symbols of known vulnerabilities finds 13 in each of them, ten in the standard library and three in gRPC. A finding of that kind says the vulnerable code is in the file. It does not say that a path to it exists, and it does not say that anyone can attack the program. A scan of the source did find call paths into `crypto/tls` and `encoding/asn1` in all five repositories, and into `encoding/xml` in three of them. We did not assess whether any of them can be reached with what a program is given to read, and the fix does not depend on that.
- **gRPC 1.82.1 has three published advisories:** GHSA-2v4p-qf9q-27wj (a crash in xDS servers), GHSA-vp52-pcj8-j9qc (memory exhaustion through fragmented HTTP/2 data frames) and GHSA-qc2q-p7wx-3px3 (a bypass of the xDS RBAC filter). gRPC is now 1.83.2, the lowest release that closes all three; the first advisory still affects 1.83.0 and 1.83.1. The programs start no gRPC server and use no xDS: `grpc.NewServer` and `grpc.NewClient` appear only in two tests, over in-process connections. This holds for the programs we publish. A consumer who imports these packages and builds a gRPC server of their own is not covered by it. `golang.org/x/net`, `x/sys`, `x/text`, `x/sync` and `genproto/googleapis/rpc` rise with gRPC.

### Built

- **`go.mod` of each repository now has `toolchain go1.26.6`.** The `go` line stays at 1.26.4, because it is the minimum a consumer of the module must have and raising it would force 1.26.6 on them. The official CI and the release build with Go 1.26.6. The `toolchain` line is a recommendation: which Go your own machine uses follows your `GOTOOLCHAIN` setting. See the [build guide](docs/build.md).
- **The demo image builds with Go 1.26.6**, both the builder stage and the controller.
- **`make check-docs` accepts either the `go` line or the `toolchain` line** as the Go version a document may state.

### How to check a file

`go version -m <file>` prints the Go version and the gRPC version a program was built with, and `govulncheck -mode=binary <file>` scans it for known vulnerabilities.

### Known limitations (unchanged)

- The files attached to earlier releases are not rebuilt. They stay as they were built.
- `go install` and `go run` with `@v0.10.4` still fail because of the `replace` lines in `go.mod`; importing a package as a library works. See the [build guide](docs/build.md).
- The limitations of v0.10.3 about Korean search and the limitations of v0.10.1 about `PQCOTA_AUTO_DDL=0` and a non-positive observation window are unchanged.

---

## v0.10.3 — The Korean documents are complete, and four statements are corrected (2026-10-02)

**Goal** — give the Korean reader the whole documentation, and correct four statements that said more than the code does. **No code and no contract changed.** The commands, the `.proto` files and the generated code are the same as in v0.10.2; the stage repositories differ only in their documents and in the release number those documents state.

**One release is five tags**, as before: `pqcota-common`, `pqcota-inventory`, `pqcota-discovery`, `pqcota-provisioning` and `pqcota` all carry `v0.10.3`.

### Built

- **Korean documents for everything but the release notes and the third-party notices.** Added to the five of v0.10.2: the developer home page, the build guide, the environment-variable reference, the guide to changing a contract, the checks and gates, the compatibility policy and the licensing guide; the README, command reference and examples of each stage repository (and the contract overview and data model of `pqcota-common`); `CONTRIBUTING`, the code of conduct and the security policy; and the guides under `demo/`. That is 38 translated documents, served as 40 pages of the Korean site (`/pqcota/ko/`) with a language switch on all 38 pairs. The third-party notices stay in English because they are legal notices.
- **The Korean site and the English site now show the same set of pages.** The English addresses that already existed are unchanged.
- **The landing page** has the source link at the top and the five repositories as cards; with Korean selected, its links go to the Korean pages.

### Fixed

These are statements in the documents, not behavior. Nothing the programs do changed.

- **The clean-up of the discovery playbook was described as total.** The documents said the playbook leaves nothing on the node. It removes only its staging directory (`/tmp/pqcota-collector`), and only when the run completes without failure; after a failure the directory stays. On the Java attach path the observed JVM also writes `/tmp/pqcota-providers-<pid>.txt` in its own `/tmp`, which nothing removes. *Which version it entered in:* not traced to a release. *What came out wrong:* a reader could believe a node was clean when it was not.
- **The security policy named the wrong thing as signed.** It said the history records carry the ed25519 signature. The signatures are on a collection result (the collector signs it, and `pqcota-ingest` checks it when a verification key is configured) and on a plan approval (`pqcota-approve` signs it, and `pqcota-provision` checks it). History records are not signed. *Which version it entered in:* not traced to a release. *What came out wrong:* a reader could believe stored history carries a signature it does not carry.
- **The licensing guide named a CI license scanner that does not exist.** It said such a scanner blocks a cross dependency. No license scan runs in CI; the separation is kept by review.
- **The provisioning examples gave the wrong rollback order.** They said rollback is the exact reverse of apply. The code and its test run `pre`, deactivate, remove, `restart`. The demo guide also said six steps and an L2 playbook; the demo has seven steps (`0/6` to `6/6`) and generates L2 and L3 playbooks, and the recording guide had the wrong path of the provenance file (`out/clips/<lang>/PROVENANCE.txt`).

### Known limitations (unchanged)

- Search in Korean is by prefix, so a word with a particle attached matches fewer pages. The check that a Korean page marks its links to English pages works per block, not per link.
- `go install` and `go run` with `@v0.10.3` still fail because of the `replace` lines in `go.mod`; importing a package as a library works. See the [build guide](docs/build.md).
- The limitations of v0.10.1 about `PQCOTA_AUTO_DDL=0` and a non-positive observation window are unchanged.

---

## v0.10.2 — The documentation site goes live, in English and Korean (2026-10-02)

**Goal** — publish the documents of v0.10.1 as an online site, and give the people who read Korean the
five documents they most need in Korean. **No code and no contract changed.** The commands, the `.proto`
files and the generated code are the same as in v0.10.1; the stage repositories differ only in the
release number their documents state.

**One release is five tags**, as before: `pqcota-common`, `pqcota-inventory`, `pqcota-discovery`,
`pqcota-provisioning` and `pqcota` all carry `v0.10.2`.

### Built

- **An online documentation site**, <https://randyinthedev-hash.github.io/pqcota/>, built from the
  Markdown of the five repositories at one release tag, with the tools pinned to a commit. Each page shows
  the release it was built from. The addresses that already existed (`/pqcota/`, the structure diagram and
  the raw `.md` files) are unchanged. The site is built and published by hand from the `site` workflow;
  a push does not publish anything.
- **Korean documents**: the root README (`README.ko.md`), the primer on PQC migration, the FAQ, the
  reporting guide and the demo guide. They are served under `/pqcota/ko/`, with a language switch on the
  pages that have a counterpart. English stays the original; a Korean page that points to a document not yet
  translated points to the English page and says so.
- **A new landing page** with a Korean toggle, the five repositories as cards, and a link to the source at
  the top.
- **A demo video in English and in Korean**, and the pipeline that makes both from one script
  (`demo/recording`). The generated files are not kept in the repository.
- **A prose gate that also reads `.json` and `.sh`**, so the video captions and recording scripts follow
  the same rules as the documents.

### Known limitations

- **Search in Korean is by prefix.** A word with a particle attached (a postposition) matches fewer pages
  than the bare word.
- **The check that a Korean page marks its links to English pages works per block, not per link**, and it
  ignores external links.
- **In the Korean video the terminal output is English**, because the programs print English.
- **`go install` and `go run` with `@v0.10.2` still fail** because of the `replace` lines in `go.mod`;
  importing a package as a library works. See the [build guide](docs/build.md).
- Both limitations of v0.10.1 about `PQCOTA_AUTO_DDL=0` and a non-positive observation window are unchanged.

### Not done

- The developer documents and the per-stage references are not translated.

---

## v0.10.1 — Two commands ignored the organization, and the documents were rewritten (2026-10-01)

**Goal** — fix two commands that wrote to the wrong organization, and replace the documents written for
the people who built this with documents written for the people who use it. **No contract changed.** The
only edits to the `.proto` files and the generated code are comments; no field, number, type or enum value
differs from v0.10.0.

**One release is five tags**, as in v0.10.0: `pqcota-common`, `pqcota-inventory`, `pqcota-discovery`,
`pqcota-provisioning` and `pqcota` all carry `v0.10.1`.

### Fixed

- **`pqcota-hosts` and `pqcota-profile` ignored `PQCOTA_ORG`.**
  - *What was wrong.* When either command opened the metadata store through `--dsn` (endpoints and
    profiles), it did not pass the organization on, so it **always wrote to the `default` organization.**
    With `PQCOTA_REQUIRE_ORG=1`, neither command could open the store at all, whatever `PQCOTA_ORG` said.
  - *Which version it entered in.* v0.2.0, the release that added the organization axis. Both commands
    already opened the store without an organization there, and stayed that way.
  - *What came out wrong.* In a deployment that sets an organization, the endpoints and profiles these two
    commands wrote landed in `default`, while `pqcota-inventory` reads under the configured organization,
    so that metadata did not show up in its results. A deployment that never sets `PQCOTA_ORG` saw no
    difference.
  - **Rows already written to `default` are not moved automatically.** The tool cannot know which
    organization they belonged to, and moving them would risk filing them under the wrong one. To move
    them, decide the organization yourself, set `PQCOTA_ORG`, and run the command again: the new rows
    appear under that organization and the old rows stay where they are.
  - *Tests.* Each command has rule tests (no database) and a Postgres test for the default organization,
    an explicit one and the required mode. Without the fix they fail.
- **`pqcota-jvmscan` explained a probe result wrongly.** When it found a JVM but was not given an agent,
  the note said "no JVM was running". The note now says which of three things happened. The result itself
  did not change; only the explanation did.

### Built

- **Documents for readers who do not write code.** A new front page, a build guide, a reporting guide for
  people who receive the report, an FAQ, and a primer on PQC migration. They state what observation can and
  cannot show, and every claim was checked against the code.
- **Documents for contributors.** A developer home page, an environment-variable reference, a guide to
  changing a contract, and a guide to the checks and gates.
- **Paths moved.** The documents now live at `docs/build.md`, `docs/reporting-guide.md`, `docs/faq.md`,
  `docs/pqc-migration-primer.md`, `docs/developers.md`, `docs/environment-variables.md`,
  `docs/change-a-contract.md` and `docs/checks-and-gates.md`. Links to the v0.10.0 layout need updating.
- **A build for an online documentation site** (`tools/site`): it gathers the Markdown from the five
  repositories at one tag, with a pinned tool version, a pinned page list and a link check. **Nothing is
  published from it yet. GitHub Pages has not been switched over;** the site you can reach at
  `https://randyinthedev-hash.github.io/pqcota/` is still the hand-written landing page, whose display
  now defaults to English (the Korean toggle stays).

### Known limitations (unchanged)

These are not new and are not fixed here. They are written down so nobody is surprised.

- **`PQCOTA_AUTO_DDL=0` covers only the inventory history schema.** The metadata store and the provisioning
  record store create their tables regardless.
- **A zero or negative observation window is not an error.** `pqcota-netcap` accepts it, and the window
  actually used is 3 seconds; the start-up message still prints the value you gave.

### Not done

- **Pages is not switched to the new site**, and no policy has been decided for the two limitations above.

## v0.10.0 — The repository is split into five (2026-09-30)

**Goal** — give the contracts, the shared code and each stage a module of their own, so each has one
owner and a dependency direction that a machine checks. Nothing observable changes: the wire format, the
signatures and the behavior of every command are the same as v0.9.1. **Every consumer changes its imports.**

**One release is five tags.** `pqcota-common`, `pqcota-inventory`, `pqcota-discovery`,
`pqcota-provisioning` and `pqcota` all carry `v0.10.0`, and the release workflow builds from the five
together. The stage modules do not release on their own schedule.

### Built

- **Five repositories.** `pqcota-common` holds the contracts (`proto`, `gen`), `pkg/kernel`, `pkg/org`
  and `pqcota-keygen`. `pqcota-inventory` holds the inventory stage. `pqcota-discovery` holds the
  collectors, their commands and the reference playbook. `pqcota-provisioning` holds the provisioning
  stage. `pqcota` keeps the demo, the checks across stages, the gate tools and the release bundle.
- **The dependency direction is a rule, and `make check-deps` enforces it across the five.**
  `common ← inventory ← {discovery, provisioning}`. Discovery and provisioning never reference each other,
  and inventory references neither. Before the split, inventory used code that lived under discovery
  (`history`, `normalize`, `resultio`). That code now lives in inventory, which is why the split needed
  no cycle.
- **Sibling modules resolve through `replace => ../pqcota-*` for local work, and `require` names the
  real tag.** A consumer outside this workspace ignores the `replace` and fetches `v0.10.0`.

### Module path mapping

Every path below is under `github.com/randyinthedev-hash/`. Left is the v0.9.1 path (inside `pqcota`),
right is the v0.10.0 path.

| v0.9.1 | v0.10.0 |
|---|---|
| `pqcota/gen/pqcota/{common,discovery,inventory,provisioning}/v1` | `pqcota-common/gen/pqcota/{common,discovery,inventory,provisioning}/v1` |
| `pqcota/pkg/kernel/...` (`machineid`, `posture`, `registry`, `scope`, `sign`) | `pqcota-common/pkg/kernel/...` |
| `pqcota/pkg/org` | `pqcota-common/pkg/org` |
| `pqcota/pkg/inventory/...` (`declaration`, `ingest`) | `pqcota-inventory/pkg/inventory/...` |
| `pqcota/pkg/discovery/{history,normalize,resultio}` | `pqcota-inventory/pkg/inventory/{history,normalize,resultio}` |
| `pqcota/pkg/discovery/procs` | `pqcota-discovery/pkg/discovery/procs` |
| `pqcota/pkg/provisioning` | `pqcota-provisioning/pkg/provisioning` |

Commands move with their stage: `discovery/cmd/*` and `discovery/collectors/*` to `pqcota-discovery`,
`inventory/cmd/*` to `pqcota-inventory`, `provisioning/cmd/*` to `pqcota-provisioning`, and
`pqcota-keygen` to `pqcota-common/cmd`. The `pqcota` module keeps `tools/checkprose`, so
`go run github.com/randyinthedev-hash/pqcota/tools/checkprose@v0.9.1` and later tags keep working.

### Learned

- **The wire format did not change.** Only the `go_package` option of each proto file did. `buf breaking`
  (FILE) of the new contracts against v0.9.1 reports nine `go_package` differences and nothing else.
  From this release on, `pqcota-common` compares against its own previous tag, and v0.10.0 is the first
  baseline.
- **A path change is a decision about the people who import it.** See
  [compatibility policy](docs/compatibility.md), on module paths.

### Not done

- **A change in a stage repository does not yet start the checks that span stages.** The integration
  checks run on this repository's own pushes and pull requests. Until a stage repository triggers them,
  run `make all` here after changing a stage.

## v0.9.1 — The prose gate lives in this repo (2026-09-17)

**Goal** — keep `tools/checkprose`, the checker that stops once-removed Korean expressions from
creeping back into documents, HTML and tool output, in this repo, and let other repos run it with
`go run github.com/randyinthedev-hash/pqcota/tools/checkprose@v0.9.1` instead of copying the code.
Contracts and binaries are the same as v0.9.0.

### Built

- **`make check-prose`**: fails when a word listed in `rules.tsv` grows past the baseline, and also
  when it shrinks, so the baseline gets lowered. Markdown is read with code blocks and inline code
  masked, HTML with code·pre·script·style and comments masked, Go with string literals only. English
  twins (`*.en.md`) are not read. The 128 hits that remain today are carried by `baseline.tsv`.
- **Notices (`notices.tsv`) are not a gate.** Things a machine cannot separate from legitimate use
  (a spaced hyphen that is a proper separator in headings and tables) are only reported as candidates.
  They never fail the run and never enter the baseline.
- **All configuration lives in one directory and the code knows nothing about the repo.** Rules,
  notices, overlap words, the baseline, and the list of non-Markdown files to read (`files.txt`) come
  from `-dir`. Another repo only needs its own configuration directory.

### Learned

- **Rules kept by eye do not survive.** Em dashes were removed from `.md` on 2026-08-25 but stayed in
  `.html`, and "조용히" (silently) piled up past fifty lines afterwards. Only rules a machine enforces
  remained.
- **A checker belongs to the repo that originates it, not to the repos that use it.** Copying the same
  code into every repo means every rule change has to land in three places in lockstep, and which copy
  is the original becomes a licensing question. With this repo owning it and others pinning a version,
  both problems disappear.

## v0.9.0 — Tracing an action back to the snapshot state it came from (2026-09-11)

**Goal** — make `derived_from_snapshot_id` fillable. The side producing the plan normalizes the same
results under the same rules and gets the same fingerprint; the history finds the snapshot by it and
records it. **Every existing approval signature becomes invalid** (see "What changes for consumers").

### Built

- **The reference fingerprint v1** (`history.ContentHashV1`, format `pqcota-snapshot-content/v1`). It
  answers a **different question** than the dedup fingerprint — not "was the same state observed
  again?" but "which snapshot state did this action come from?". It includes the ruleset version, the
  excluded count, the layers covered and the edge's app, and sorts edges by every stable field. **v1 is
  frozen.** A change means v2. A test pins the value of a fixed input.

- **Per-node merging is deterministic.** Results are sorted by time, collector and content; a finding
  that arrives differently keeps the most recent and says so in the note; edges merge only on an exact
  match of every stable field; no completeness note is dropped. The order of result files no longer
  changes the snapshot.

- **The history looks up by fingerprint.** A `content_hash_v1` column and an `(org, node_id,
  ruleset_ver, content_hash_v1)` index on `pqcota_snapshots`. `SnapshotLookup{ByID, ByContentHashV1}`
  is implemented by Postgres and the in-memory store. `Store` was not widened — it is public, and
  widening it breaks whoever implements it.

- **Actions carry their evidence.** `RemediationAction.evidence_sources[] = {finding_id, snapshot}` —
  which finding, in which snapshot state. The reference (`SnapshotReference`) is either the history's
  real id or a content fingerprint (`{format_version, digest, ruleset_version}`), and names the
  **source node** (the name the history stored it under). The plural unit is "evidence", not
  "snapshot": listing snapshots alone leaves a single `finding_id` that cannot say which finding in the
  second snapshot is the basis. The plan-level `derived_from_snapshot_id` stays as a compatibility path.

- **Evidence must say what it is evidence of.** `evidence_sources[].finding_id` cannot be empty, and the
  compatibility `finding_id` must equal `evidence_sources[0].finding_id` — **empty is not an exception.**
  Allowing empty would let old consumers read no basis while new ones read the primary. A mismatch leaves
  that evidence unresolved and counts as incomplete.

- **The generator actually resolves references.** Shape is checked without `--dsn` (malformed → exit
  3); with `--dsn` it looks the reference up, checks that **the found snapshot contains the finding**,
  and records the submitted reference paired with the real id in
  `ProvisioningRecord.snapshot_resolutions`. Not found → exit 3, and the warning names the possible
  causes as values (another history, the source node's name, the ruleset, the scope policy, the result
  set). `pqcota-records` shows it as a `snapshot:` line. This closes the record → plan → snapshot chain.

### Fixed

- **Per-node merging depended on input order** (v0.1.0–v0.8.0). Duplicate findings, duplicate edges and
  the completeness note were all "first one wins". **What came out wrong**: reordering result files
  changed the snapshot. Which of two collectors' views of one asset survived depended on directory
  order, and the later collector's gap note vanished. The ruleset version moved to `pqcota-enrich/v2`
  because the same input now yields a different snapshot.

- **Edge identity was too narrow** (v0.1.0–v0.8.0). Only direction, protocol and negotiated group.
  **What came out wrong**: two observations differing only in cipher or app folded into one, keeping the
  first.

- **Deduplication folded on the old fingerprint.** Keeping the v1 column while still folding on the old
  fingerprint would have reused old rows with an empty v1 forever, leaving the column empty and the
  references unresolvable. Folding now keys on v1. **The first ingest after upgrading creates a new row
  even for an unchanged state** — a mark of the migration, not a change. Old rows keep an empty v1 and
  are not back-filled.

### What changes for consumers

- **Every existing approval signature is invalid.** The action's evidence is part of `CanonicalPlan`.
  An empty list still occupies a slot in the canonical form, so plans that had no evidence must also be
  re-approved. Left uncovered, a reference could be swapped after signing and "traceable" would not be
  a guarantee.
- **Old consumers cannot read new plans.** Generators and approvers up to `v0.8.0` do not know
  `evidence_sources`; `protojson` rejects unknown fields, so they refuse the plan. Roll back with the
  same release of the generator.
- **The ruleset version is `pqcota-enrich/v2`.** History comparison shows "the rules changed, so a
  derived value moved". Downstream rebuilds its combined identifier.
- **The first ingest after upgrading creates a new row even for an unchanged state.** A mark of the
  migration, not a change.

## v0.8.0 — Approval finalizes the plan (2026-09-11)

**Goal** — separate judging from approving execution by contract status. The judging side hands over
`IN_REVIEW`; approval raises it to `FINALIZED`.

### Built

- **`pqcota-approve` raises the status.** A judged plan arrives as `status=IN_REVIEW` with the approval
  slot and `finalized_at` empty; the first approval raises it to `FINALIZED`, stamps `finalized_at`,
  and **then** signs. `CanonicalPlan` covers both fields, so the other order would break the signature
  just made. Further approvals change nothing and only add a signature — two approvers must sign the
  same canonical bytes for both to verify. The per-status behaviour lives in one place,
  `provisioning.PrepareApproval`, and `check-gates` checks that it is wired.

- **Structure is checked before approval.** There must be actions, each with a target node and a kind
  (the same content layer as `Executable`). It runs for the first approval **and** for further ones — a
  plan whose actions were removed after the first approval must not collect another. A plan that fails this and then gets signed becomes
  "approved, yet not executable" — a state in which nobody can say what the approver took
  responsibility for.

- **Corrupt plans are refused.** `IN_REVIEW` with an approval or a `finalized_at`, or `FINALIZED`
  missing either, is not approved. `FINALIZED` only ever comes from an approval, so an empty field means
  the status was edited in.

- **The contract comment is corrected.** Despite its name, `FinalizedPlan` is an envelope that carries
  `IN_REVIEW` too. Renaming would break consumers, so the name stays and the comment says so.
  `buf breaking` does not object to comments.

### Fixed

- **`pqcota-approve` never looked at status** (v0.7.0–v0.7.6). It signed whatever came in, including
  `DRAFT`. **What came out wrong**: nothing executed, because `Executable` blocked it downstream. But
  approval was an act that never checked what it was about, and when the plan-producing side put an
  unverifiable label into the approval slot, the plan had the shape of `FINALIZED` with an approval
  entry and **looked as though it satisfied the structural gate.** That shape is now refused as corrupt.

- **The samples and the demo carried labels on `FINALIZED`** (v0.1.0–v0.7.6). Fourteen sample plans
  had values like `"reviewer:alice"` in the approval slot, and the three demo plans wrote `FINALIZED`
  with no approval slot at all. **What came out wrong**: the docs said the samples were not approved
  plans, but their shape said otherwise, and every normal run printed "it is a label and proves
  nothing". A warning that always fires is never read. All seventeen now arrive as `IN_REVIEW` with the
  approval slot and `finalized_at` empty.

### What changes for consumers

**Whoever writes a plan by hand does not write `FINALIZED`.** Leave it `IN_REVIEW` and run
`pqcota-approve`. A plan previously written as `FINALIZED` with an empty approval slot is now
**refused as corrupt** — set its status back to `IN_REVIEW`. A plan that skipped `pqcota-approve` used
to be refused with "approvals cannot be checked" and is now refused with "status is not `FINALIZED`".
Same procedure, different message.

## v0.7.6 — The gate matches the whole family (2026-09-11)

**Goal** — catch the old copies that survive a ruleset bump.

### Fixed

- **Only copies of the current version were caught** (v0.7.4–v0.7.5). Once the constant moves to
  `pqcota-enrich/v2`, a leftover `pqcota-enrich/v1` passes as "not the current value, so not a
  placeholder". **What came out wrong**: that leftover is exactly what needs catching. A copied value
  does not follow the constant, so **code stamping the old version quietly survives**, and from then on
  those snapshots look as though the current rules produced them. The family prefix
  (`pqcota-enrich/`) is now derived from the constant, catching past and future versions alike. The
  check does not depend on the constant's current value, so bumping it needs no test edits.

> **This gate took three releases to get right** (`v0.7.4` introduced it, `v0.7.5` made it pass its own
> rule, `v0.7.6` widened it to the family). All three were the same kind of defect: correct today,
> wrong after the next change. When writing a checker, ask what it catches **after the value moves**,
> not what it catches now.

## v0.7.5 — The checker passes its own rule (2026-09-11)

**Goal** — actually establish what `v0.7.4` promised: that a placeholder cannot come back.

### Fixed

- **The gate was doing the very duplication it forbids** (v0.7.4). The authoritative constant's value
  was copied into the checker, and the checker's own file was therefore excluded from the scan.
  **What came out wrong**: a copied value does not follow the constant. Once the ruleset version moves,
  **copies of the new value go uncaught.** It worked today and guaranteed nothing tomorrow. The
  constant is now read from `normalize` and the name is matched by segment, so the checker passes its
  own rule with no exemption. A test holds that in place — copy the value again and it breaks.

## v0.7.4 — The delegated intake endpoint stamps the ruleset too (2026-09-11)

**Goal** — make it impossible for a placeholder to come back.

### Fixed

- **`pqcota-cbom-ingest` was still stamping `ruleset-demo`** (v0.1.0–v0.7.3). v0.7.3 said the ingest
  placeholder was fixed, but **only one of the two ingest endpoints actually moved.** This command is
  the documented endpoint for receiving external CBOMs (delegated intake), not a demo path, so history
  built from CI-produced CycloneDX still could not answer "did the rules change, or did something?"
  after v0.7.3.

### Built

- **`check-gates` blocks ruleset placeholders.** It finds string literals that look like a ruleset
  identifier in tracked Go files; the file declaring the constant and the tests are exempt. It lives in
  the same gate as the wiring check because it is the same failure: the rule is written down, the
  product uses its own value instead, and **nothing fails while the guarantee quietly disappears.**
  That is how two endpoints carried the same defect across two releases. The word `ruleset` inside a
  format string is a label, not a value, so it is not flagged.

## v0.7.3 — This repo owns the enrichment ruleset version (2026-09-10)

**Goal** — give the rules that produce derived values a version of their own.

### Built

- **`normalize.RulesetVersion`** (`pqcota-enrich/v1`). It moves only when the rules that produce derived
  values (`evidence_strength`, `pqc_readiness`, posture, maturity) change. **It is not the release
  version** — editing prose or adding a CLI does not change what those rules produce. Consumers append
  their own ruleset version to it, because reconciliation and plan conversion are not this repo's rules.

### Fixed

- **Ingest stamped `ruleset-demo` onto snapshots** (v0.1.0–v0.7.2). A placeholder went into the real
  history. **What came out wrong**: history comparison uses this value to tell "the rules changed, so a
  derived value moved" apart from "something actually changed", and every snapshot carrying the same
  placeholder could not answer that. The two view-only paths (`pqcota-discover-view` and the local view)
  carried `ruleset-1` and `ruleset-demo` too.

## v0.7.2 — The controller CLIs ship too (2026-09-10)

**Goal** — let someone who took only the release run all three stages.

### Built

- **A controller bundle is attached to the release.** `pqcota-ctl-linux-amd64.tar.gz` and `-arm64.tar.gz`
  carry every CLI, including ingest (`pqcota-ingest`), query (`pqcota-inventory`), approval
  (`pqcota-approve`) and generation (`pqcota-provision`). It is kept apart from the node bundles **by where
  they go**: those are carried onto the hosts you observe, this one sits on the single central machine.
  Building the operator CLIs from source used to be the only way, so anyone who took only the release could
  observe and go no further.

## v0.7.1 — Two places where the document ran ahead of the code (2026-09-10)

**Goal** — fix the wording v0.7.0 left out of step. No code changes.

### Fixed

- **A comment on the approval check contradicted its own next sentence** (v0.7.0). Replacing the paragraph
  left the old opening line, "with no keys it does not block", sitting right above "with no key to check
  with, it refuses by default". **What came out wrong**: it told anyone reading the code the opposite of the
  default. The behaviour was refusal from the start.
- **The README described the release contents too broadly** (v0.1.0–v0.7.0). Saying only "per-architecture
  static binaries" read as if everything shipped. What actually ships is **the collectors that go onto
  target nodes, plus the JVM sidecar**; the controller CLIs are built from source. The release body said so;
  the README did not. **What came out wrong**: someone who took only the release would go looking for
  commands that were never there. Fixed in both languages.

## v0.7.0 — Tightening plan intake and execution safety (2026-09-10)

**Goal** — stop execution from discarding judgements that arrived inside the contract, and **stop
counting what could not be checked as a pass.** The deployment-readiness review pointed at these.
**This is not the release that completes the end-to-end handoff** — filling the plan in on the way out,
and the approval handoff itself, are still open.

> **Read before upgrading.** Two defaults changed, so **existing automation will not pass as-is.**
> ① With no key to check approvals with (`PQCOTA_APPROVAL_KEYS`), it **refuses with exit 1**; pass
> `--allow-unverified-approvals` to go on knowingly. ② A plan with blanks still produces the artifact but
> **exits 3**; pass `--allow-incomplete`. ③ An unknown `--level` is now **exit 2** (it used to fall back
> to L2 silently).

### Built

- **Approvals are checked with the approver's key.** The shape is `<approver>:ed25519:<base64>`, and the
  approver id lives inside the signature, so verification uses **only that person's registered key**. The
  signature covers the whole plan except the approvals themselves, so **it covers the order of the actions
  and `status` too** — an approval given on a draft cannot be moved onto a finalized plan.
  `PQCOTA_APPROVAL_KEYS` is a `<approver>=<public key>` map for this reason: a bare list of keys lets a
  signature that passes under any key arrive wearing any name.
- **With no key to check with, it refuses.** It used to warn and go on, and closing that path happened only
  where a deployment set `PQCOTA_REQUIRE_APPROVAL=1`, which leaves approval integrity as something you
  *can* close. The one way to open it knowingly is `--allow-unverified-approvals`, and **it has to be
  written on the command line** — an environment variable would hide what was verified in shell config.
- **The generator follows the per-asset delegation level.** `automation_level` is a first-class property of
  the action in the contract. `--level` is now **the default for actions the plan leaves unset**. Rollback
  splits by the same rule, and the activation warnings are per action.
- **A plan that does not state the level counts as having a blank.** When it is unset the level comes from
  `--level`, and that flag is **outside the approval signature** — the signature covers the plan, not the
  command line that invokes it. So the effective level of an unset action is not covered by the approval,
  and that is now reported by name. It does not block: deciding the level on the command line is a
  legitimate path, for instance when trying one node in place.
- **A plan with blanks exits 3.** The artifact is still produced — filling blanks in by hand is a legitimate
  path, so it does not block — but it does not finish as a success. To accept it knowingly,
  `--allow-incomplete`. It is kept apart from a refusal (1) because what you have to fix differs.
- **The execution gate looks at minimum executable content, not only procedure.** If an action has no target
  node, or its kind is `UNSPECIFIED`, it **refuses before producing anything**. The tool does not guess the
  plan, so rather than ship a fragment stating something untrue it blocks.
- **Blanks a person can fill are reported by name alongside the artifact.** Actions whose target does not
  resolve to a hybrid group and therefore **turn nothing on when deployed**, actions whose provider class is
  empty so a placeholder ships, and plans with no basis to trace back to. The artifact is produced and the
  run **exits 3**. On rollback, missing activation hooks and traceability gaps are reported the same way.
- **Five more gates.** A rule written down but never called by the product; the Go version in the docs
  against `go.mod`; the test level counts; the governance numbers; and the section structure of a Korean document
  against its English counterpart.
- **CI brings up Postgres.** The five org-isolation cases ran there for the first time. The case that needs
  `CAP_NET_RAW` is run once more on its own.
- **Result files are told apart by content, not by extension.** The place where a name could lie is gone.
- **The rollback playbook states what it undoes.** It **removes the artifacts this plan manages at their
  fixed paths.** Originals were never overwritten and survive, but if a second run deployed under the same
  name and path, the first run's pqcota artifact is already overwritten — undoing it then deletes the file
  instead of restoring the earlier one. **It is not a version rollback.**

### Learned

- **What a signature protects and what execution follows can diverge.** The approval signature covers
  `automation_level`, but the generator did not read it. An approver signed "the payment server goes no further
  than L1" while execution flattened everything with `--level l3`. When the judgement that split delegation
  by risk disappears at execution time, the stage boundary stops working as a gate.
- **Closing a default moves every place that command is written down.** Making approval checks mandatory
  left five documented paths that no longer produce a playbook. The lesson that changing one word moves four
  places turned out to hold for exit statuses too.
- **A skip is only counted if it reaches the log.** The workflow comment promised to record what was
  skipped, but without `-v` no skip was ever printed — which is why nobody noticed that five Postgres cases
  had never run in CI. The document was ahead of the code.
- **Cases with opposite environments cannot be measured in one run.** TD-NETWORK-15 needs `CAP_NET_RAW`;
  TD-NETWORK-16 needs its absence. No single runner satisfies both, so it runs twice.
- **The commit-count gate has to be re-checked after committing**, because committing raises the number the
  gate compares against.
- **Splitting traffic observation from asset scanning is a design question first.** The implementation went
  in and came back out. The merge rule for repeated observations and the merge key disagreed in three
  places; dividing the cadence without settling that leaves edges that never accumulate.

### Fixed

- **The generator ignored the per-asset delegation level** (v0.1.0–v0.6.7). It never read the per-action
  value and emitted every action at the global `--level`. **What came out wrong**: in a plan mixing levels,
  assets finalized at a lower level still received activation and restart tasks.
- **Approvals were only counted** (v0.1.0–v0.6.7). A single string like `reviewer:demo` passed.
  **What came out wrong**: a plan carrying an approval nobody could verify passed as grounds to execute.
- **The CLI never called the execution gate** (through v0.6.7). The rule had tests and the documents
  promised it, but the product path only compared status. **What came out wrong**: a finalized plan with no
  approvals and no action content was handed a playbook. `check-gates` now catches that class.
- **An unknown `--level` fell back to L2 silently** (v0.1.0–v0.6.7). `--level L3` differed only in case and
  landed on the default. **What came out wrong**: it handed over an artifact with no activation or restart
  while reading as if the request had been honoured. A level is delegation by risk, so running lower than
  asked is as wrong as running higher. It is exit 2 now.
- **CNG still said "not yet"** (v0.6.0–v0.6.7). Documents and comments called it unimplemented after real
  hardware had confirmed it. **What came out wrong**: it told readers something worked when it did not.
- **Four words that had been reverted survived in other file types.** `실기` in 12 places,
  `저장된 값과 갈린다` in 4, `해소` in 22, `조용히 틀린다` in 2. Sweeping the documents had not covered
  `.proto`, `.sh` and comments. **What came out wrong**: the documents and the code called the same thing by
  different names.

## v0.6.7 — One name per thing (2026-08-21)
**Goal** — make the same thing carry the same name everywhere, and turn what v0.6.6 exposed — "the
same list in two places drifts apart" — into **a gate**.

> **One value on screen changes** — the top PQC maturity goes from `standard` to **`fips-standard`**
> (① below). Anything scraping the output has to follow that string.

### Built

- **`make check-collectors`** — checks that the collectors the release workflow **builds** and the
  ones the reference playbook **deploys** are the same set. They really did drift in v0.6.6. On a
  mismatch it prints what differs along with both lists. If either file changes shape so that nothing
  can be read, **that fails too** — passing quietly would leave the gate blind. CI runs it.

### Fixed

- **① The PQC maturity was named one way in the data and another on screen** (v0.6.2–v0.6.6).

  **What was wrong** — the stored value is `fips-standard`, while the display label was just
  `standard`. The split appeared when the Korean `표준` was translated in v0.6.2; in Korean there was
  nothing to collide with.

  **What came out wrong** — seeing `X25519MLKEM768 [standard]`, a reader could not tell whether it was
  the `fips-standard` from the maturity table in the architecture.

  **What changes** — the screen now prints **the value itself** (`[fips-standard]`), returning the
  constant rather than re-typing the string, so the display follows if the value ever changes. The
  samples (`discover-view.txt`, `topology.svg`, the README console blocks) were regenerated **by
  running the demo again**.

- **② `CONFIRMED` lives in two different enums, and one place abbreviated it** (v0.1.0–v0.6.6). The
  root README's console block said `[CONFIRMED]` where the screen prints
  `[EVIDENCE_STRENGTH_CONFIRMED]`. Abbreviated, it is indistinguishable from `ReconState.CONFIRMED`.
  The block now quotes the screen — so a bare `CONFIRMED` in the documents always means `ReconState`.

- **③ Three states were called by three different kinds of name** (v0.1.0–v0.6.6). The demo README
  wrote `CONFIRMED/shadow/unobserved` — a contract name, a gloss, and a plain word. Nothing told the
  reader whether `shadow` was `UNDECLARED` or a fourth thing. The names are now
  `CONFIRMED`/`UNDECLARED`/`UNOBSERVED`, and `shadow` stays only where it **explains** what
  `UNDECLARED` is.

- **④ The English documents used a different name from the screen** (v0.6.2–v0.6.6). The root
  `README.en` console block said `quantum posture` and `posture totals`, while the screen prints
  `quantum-resistance grade` and `grade totals`. The Korean side moved to 등급 in v0.6.2 and the
  English side did not follow. Four prose sites were aligned as well. Released identifiers such as
  `pkg/kernel/posture` and `QuantumPosture` are untouched.

## v0.6.6 — The release bundle had drifted from the playbook (2026-08-21)
**Goal** — fix what fails when you download it and run it. And make the sentences that could only be
read with another document open say what they mean where they stand.

### Learned

- **The same list kept in two places drifts apart in silence.** The set of collectors to put on a
  Windows node lived in both the release workflow and the playbook, and nothing caught it when only
  one changed. A comment in the workflow now says it must match the playbook — but **that is not a
  gate.**

### Fixed

- **① `pqcota-jvmscan` was missing from the Windows bundle** (v0.6.3–v0.6.5).

  **What was wrong** — v0.6.3 made the Windows block of `discover.yml` deploy **both**
  `pqcota-cngscan` and `pqcota-jvmscan`, while the release workflow still built only `cngscan`.

  **What came out wrong** — **download the release, run the playbook, and it fails at deployment.**
  During the real-hardware run `jvmscan.exe` was built by hand, so this path was never exercised.

  **What changes** — the bundle carries both (`pqcota-windows-amd64.zip`).

- **② Sentences that could only be read with another document open.** The symbols pointed somewhere
  the document itself never defined.

  | Where | What | Now |
  |---|---|---|
  | root README, support table | `layer ① is Linux-only; ② and ③ are OS-independent` | **the path that attaches without a JDK is Linux-only**, spelled out |
  | 〃 | "the observed lane and the declared lane" | **what a machine saw and what a person wrote down** |
  | 〃 | `(measured up to 25)` | `measured up to JDK 25` |
  | collector deployment | `①` meant both a **deployment step** and an **attach layer** | the layer is spelled out |
  | [inventory/cmd](https://github.com/randyinthedev-hash/pqcota-inventory/blob/main/cmd/README.md) | "② signs it" — another document's section number, **and the wrong actor** | the **collector on the node** signs |
  | [provisioning](https://github.com/randyinthedev-hash/pqcota-provisioning/blob/main/README.md) | `L1/L2/L3` in the first sentence, explained only inside a **collapsed** diagram | the first sentence now says what they are |

- **③ `pqcota-keygen` was documented in two places** (v0.6.3). It now lives with the command, in
  [discovery/cmd](https://github.com/randyinthedev-hash/pqcota-discovery/blob/main/cmd/README.md), and the `PQCOTA_VERIFY_KEY` row points there.

- **④ The support table wrote down where we measured as if it were the supported range** (v0.6.3).
  "measured on Windows 11 build 26200" read as **only there**, which is not true — it runs on any
  Windows with CNG. What the build decides is not *whether* it works but **what you will find**
  (26200 had ML-DSA and no ML-KEM). The measurement belongs to the test map.

## v0.6.5 — Unpacking compound loanwords and an English idiom (2026-08-21)
**Goal** — untangle three words in the Korean documents. **No code changed**, and the English
documents are untouched; what changes is the Korean vocabulary for things that already worked this way.

### Fixed

- **`해소` ("resolve")** — one word had been doing five jobs, so it is unpacked per site: an IP mapped
  to a node is now "linked", a dependency `go get` could not fetch is "not fetched", an app key found
  from a process is "found", a volatile process is "linked at the time", and a FIPS gap is "filled".

- **"조용히 틀린다"** (a literal rendering of *silently wrong*) → **"오류 없이 틀린다"** — *wrong
  without raising an error*. The point is that nothing fails, not that the code is quiet.

- **`갈리다`** now only means branching. Where it meant values diverging, it is "달라진다" — one word
  covering both "splits" and "does not match" left the reader to work out which.
- Identifiers are untouched — `ProcessMatch`, `TestResolve`, `procs.Attribution`.

## v0.6.4 — The documents catch up with the code (2026-08-21)
**Goal** — close the stale spots the documents were left with after the screen and the code moved on.
**Not a line of code changed** — there is nothing to upgrade for.

### Learned

- **When the screen changes, quotations in the documents go stale quietly.** `checkdocs` looks at
  links, anchors and wording, but **not at whether the output a document quotes still matches
  reality**. Re-running the demo and diffing the quotes against the run surfaced one. That gate does
  not exist.

### Fixed

- **Four documents were brought in line with the screen and the code.** The openssl collector's
  "Assumptions" named the wrong build tag (v0.1.0–v0.6.3); the example's `os` column description
  (v0.6.3); `pqcota-cngscan` missing from the architecture document's list of collectors (v0.6.0); and
  the rollback-record quotation in `expected-output` still being Korean (v0.6.2).
- **[Observing OpenSSL on Windows] was added to the roadmap**, and the fact that `pqcota-nodescan` is
  Linux-only was written wherever that command is shown. The per-collector table stays in one place —
  the command reference.

## v0.6.3 — Windows nodes join the discovery path (2026-08-21)
**Goal** — v0.6.0 made CNG observable, but **there was no way to get that collector onto a node and the
result back.** Reach a real Windows machine with Ansible and run the whole loop.

### Built

- **`os` and `connection` columns in `hosts.csv`** — `pqcota-hosts` emits `[targets_linux]` and
  `[targets_windows]` groups plus the connection settings (`ansible_connection=winrm`, or
  `ansible_shell_type=powershell`). `targets` is their **parent**, so playbooks written against
  `hosts: targets` keep working. **The connection belongs in the CSV** because `targets.ini` is
  overwritten on every run — anything added there by hand is gone next time.
- **`discover.yml` branches on the node's OS** — `os_family` from `gather_facts` selects the three
  Linux collectors or `pqcota-cngscan` and `pqcota-jvmscan`. **Nothing is shipped to a node just to
  find out what it is.** Deploy → recon → run → fetch → clean is the same shape; only the modules
  differ (`ansible.windows` required).
- **The jvm reconnaissance runs on Windows** — Toolhelp32 for processes, and the module list for
  `jvm.dll` when the launcher is not `java.exe` (the same place as `/proc` and `maps` on Linux). It
  calls no `certutil`, PowerShell or WMI, for the same reason the cng-collector does not. **It
  also never reads another process's memory (the PEB)** — so the command line, and with it the app
  name, stays empty. That fact is carried as a value and reported on screen.
- **`pqcota-windows-amd64.zip` is attached to the release** — until now you had to build it yourself.
- **The command reference is complete again** — `pqcota-cngscan` (added in v0.6.0 but never listed) and
  `pqcota-keygen` are in, and the per-collector OS table now lives in **one** place. It also points to
  where `hosts.csv` is explained.

> **The contract is unchanged; one more kind of result appears.** Not a line of `.proto` was touched.
> But the jvm-collector can now emit a `CollectionResult` **carrying only a completeness gap, with no
> CBOM body** — a JVM that was found but could not be observed (Fixed ③ below). Anything counting
> components may receive an empty body.

### Learned

- **On Windows, privilege decides more than half of what is visible.** A normal user could not open
  **163** of 265 processes; an Administrator could not open **3** of 264. Those 3 are the floor. Java
  servers on Windows commonly run as services under SYSTEM, so running without privilege **hides
  exactly the JVMs worth looking at**.
- **The three-layer attach paid off here.** Layer ① (Go native) is Linux-only, but ② and ③ were
  already OS-independent — **there was nothing to port**. ② attached for real, and the target JVM
  printed `A Java agent has been loaded dynamically`. Attach on Windows injects a thread; this machine
  did not block it.
- **Something can be named `java.exe` and not be a JVM.** Oracle's javapath launcher shim is one. The
  JDK says so itself: `jvm.dll not loaded by target process`. There is no such shape on Linux, so
  **only real hardware could surface it**.
- **Three defects that Linux had been hiding came out on Windows** — because ① usually succeeds first,
  the client happens to be the target's own JDK, and there are no launcher shims. All three are the
  same kind: **the tool writing down something it made or borrowed as an observation.**
- **Even with every code path correct, Ansible reaching the node is its own thing.** That was
  confirmed last, against a real Windows machine over Win32-OpenSSH with a key (TD-WIN-1, TD-WIN-2).
  One thing broke, and it was a missing `ssh` client in my container — nothing in the repo.

### Fixed

- **① When the ② JDK client could not attach, it reported its own configuration as the target's**
  (v0.1.0–v0.6.2).

  **What was wrong** — `Attacher` caught the failure and read `java.security` from
  `System.getProperty("java.home")`. That `java.home` is **the client's, not the target's**.

  **What came out wrong** — the javapath shim was given **the client JDK's 13 providers**, character
  for character identical to the JVM that had genuinely been attached. The degraded marks
  (`inferred_high`, `artifact`) do not make the values right — this is **worse than an empty result**:
  a plausible answer attached to the wrong asset.

  **What changes** — ② no longer falls back; it ends with the reason. The static fallback belongs to
  the Go side, which uses **the target's** JAVA_HOME and reports a gap when it does not know it. Some
  places that used to produce values now produce gaps; what disappears was someone else's data all
  along. `StaticFallback.java` had no caller left and was removed.

- **② With no JVM running, the tool started one and reported it as an observation** (v0.1.0–v0.6.2).

  **What was wrong** — the probe path ran `java`, read that JVM's provider chain, and emitted it as
  `confirmed` / `runtime-introspection`. That contradicts `nodescan`, which only sees libssl actually
  **loaded** in `/proc`.

  **What came out wrong** — the screen contradicted itself: `1 JVMs observed · confirmed` directly
  below `recon: JVMs 0`.

  **What changes** — the value is kept but named for what it is: degraded, with the reason ("no JVM
  was running — the machine's java launcher was started for this probe"), and the headline reads
  `0 JVMs observed`.

- **③ A JVM that was found but not observed never reached the centre** (v0.1.0–v0.6.2).

  **What was wrong** — when every attach path failed, no result was emitted for that JVM at all.

  **What came out wrong** — the failure lived only on stderr, so **the centre did not even know such a
  JVM existed**. "Not observed" wore the face of "not there". netcap sends its capture failure
  onward as a gap; only this place did not.

  **What changes** — the gap and its reason travel through the contract. **No component is built** —
  an empty provider chain would read as "this JVM has no providers".

- **④ The security policy said the project was "before the first release"** (v0.1.0–v0.6.2), and the
  supported-versions table said "none yet". It now states the actual policy (no backports). For the
  same reason, sentences pinning already-working features to "as of vN" were removed — that is not an
  answer to someone asking what works now, and version history belongs to these notes.

## v0.6.2 — What the program says, in English (2026-08-19)
**Goal** — set the rule that **code and its output default to English** while the documents stay
Korean-first, and bring the whole repo in line. A console line ends up in a log and gets pasted into
an issue; there, Korean narrows who can read it.

### Built

- **The «Language» rule — [CONTRIBUTING](CONTRIBUTING.md)** — which language each kind of text
  uses, and **why**. Comments are Korean (they never leave the program). Console output, flag help,
  error values, test failure messages, and **strings that travel out through the contract** are
  English (where an error flows is the caller's decision). The three exceptions the rule sets for
  itself are written down too: comments in `.proto` and the CI workflows, comments inside SQL DDL
  strings, and the **patterns** in `tools/checkdocs` (it is a tool for catching Korean prose — what
  it **says** is English).
- **Scope** — console output and flag help, the narration in the demo and example scripts, 53 error
  values, 396 test failure messages across 65 files, and the strings carried by the contract:
  `Completeness.Note`, `Attribution.Reason`, the `Remediation` rationale, and the maturity labels
  (`standard`/`draft`/`experimental`/`broken`).
- **Regenerated samples** — the demo was actually run again and
  [expected-output](demo/expected-output/README.md) was captured fresh. The console blocks in the
  READMEs and examples now match, as do output strings the documents had only named — `added`,
  `removed` and `changed` for `-diff`. Display names in the demo and examples are English as well,
  because they appear on screen verbatim.

> **The contract's shape is unchanged; some values are not.** Not one line of `.proto` was touched.
> But the **string values** in the four places above differ, so anything branching on those sentences
> must move to the new ones. Matching on prose was never advisable — to tell reasons apart, compare
> against the `Attribution.Reason` constants.

### Learned

- **Korean has no number agreement, so some faults only surface after the move.** The `-history`
  header printed `1 change points`. The Korean original had no place to be wrong. `inventory.Plural`
  now covers the view and `pqcota-prune` alike.
- **Reordering a sentence silently misaligns format arguments.** Korean puts the subject first
  ("web-01 records: 2"), English the count ("2 records for web-01") — translate the sentence and
  `%s` and `%d` swap places while the arguments stay put. It still builds. `go vet` caught it twice;
  the fix is explicit argument indexes (`%[2]d`). **This is where translation becomes a type error.**
- **A test whose input is non-ASCII has nothing left to check once translated.**
  `safeName("노드/1")` checks that non-ASCII collapses to hyphens and leading/trailing hyphens are
  trimmed. Translating the input broke the test, and the right response was to restore the input,
  not to adjust the expectation.

### Fixed

- **Nothing.** Everything touched here is a string this release wrote itself; no published version
  emitted anything wrong. The two mistakes made during the move (format arguments, the non-ASCII
  test) were caught by `go vet` and the tests before release.

## v0.6.1 — The two gaps left in CNG observation (2026-08-19)
**Goal** — fill the two slots left open after v0.6.0. Both were confirmed in **a single run on the
real hardware**.

### Built

- **`CngAlgorithm.providers`** — for each algorithm, `BCryptEnumProviders` answers **who actually
  serves it**. The registration list (`provider_set`) only says what exists on the machine, so
  choosing what to act on needs this. Purely additive. When it could not be asked, the list stays
  **empty** — "not asked" and "asked and found none" are not written the same way.
- **Windows `hardware_uuid`** — SMBIOS Type 1, read via `GetSystemFirmwareTable('RSMB')`; no WMI or
  PowerShell. `MachineGuid` is per **installation** (a reinstall changes it), so a per
  **hardware** anchor is needed as well. The formatting matches Linux's
  `/sys/class/dmi/id/product_uuid` — the first three groups are little-endian, and without reversing
  them the same machine looks like a different UUID when dual-booted. Firmware placeholders (all
  `0x00` or all `0xFF`) are **not used as identifiers** (they would merge distinct machines into one node).

### Learned

- **A premise inherited from JCA does not hold for CNG.** In the measurement, **all 50 algorithms had
  exactly one provider** — no algorithm is served by two, so there is no priority contention at all.
  The order in `provider_set` is preserved for a different reason: **it is what was observed**, and
  sorting it would be editing the observation.
- **Of the nine registered providers, the one that actually serves algorithms is `Microsoft Primitive
  Provider`.** The other eight are key-storage providers and do not appear in an algorithm
  enumeration. This narrows "what must be touched to use ML-DSA" for v0.7.0.
- **Adding a fingerprint did not move `node_id`.** Self-id priority consults `machine-id` first, so
  `derived_from` stayed put even once `hardware_uuid` appeared. The thing to fear when adding
  fingerprints is a split history, and the priority order already covered that.
- **The SMBIOS value matched what Windows itself reports** (`Win32_ComputerSystemProduct.UUID`).

### Fixed

- **A sentence asserting something never verified**(v0.6.0).

  **What was wrong** — the contract comment, `contracts/README`, the collector README, and the test
  case table all called the order of `provider_set` a **"priority"**. That premise was carried over
  from JCA and had never been checked for CNG.

  **What came out wrong** — whoever reads the contract reads it **as a verified fact**. And the
  measurement pointed the other way: with no overlapping providers, order has no place to act as a
  priority at all.

  **What changes** — it now says the order is kept **as observed**, and whether that order means
  priority is stated as **unverified**. It will be measured again on a machine with a third-party
  provider where two overlap.

## v0.6.0 — Observing Windows CNG (2026-08-19)
**Goal** — fill `CngAxes`, which v0.1.0 **reserved as schema only**. Measure it on real Windows and
confirm the observation reaches the inventory screen. This release closes the state where the
contract had a slot but no code to fill it.

### Built

- **`pqcota-cngscan` · cng-collector** — calls
  `bcrypt.dll` directly (`BCryptEnumRegisteredProviders`, `BCryptEnumAlgorithms`). It does not invoke
  `certutil`, PowerShell, or WMI — on servers where script execution is blocked by policy, a failed
  observation must not scatter into "environment problems". **Off Windows it emits a gap, not
  an empty result**, and exits 0.
- **`CngAxes.algorithms` and `CngAlgorithm`** — added after the measurement, with new field numbers
  (purely additive), exactly as the v0.1.0 reservation note prescribed. Provider names alone do not
  answer the question (below).
- **`COLLECTION_LAYER_CNG_INTROSPECTION`** — for the same reason JCA has its own layer. It is neither
  process nor artifact but **a query of the providers registered on the machine**, so what it fails to
  see differs from every other layer.
- **The screen** — the file view and the inventory view both render CNG assets. `readiness` is derived
  through `registry.MatchPQC` and is **a summary of the observation, not a verdict**.
- **A Windows cross-compilation gate** — `make build` and CI now also build windows/amd64. It was put
  in place **before any Windows code was written**: Linux-only code leaking outside its build tag
  breaks only on Windows, and only this gate catches that.
- **A sample** — `examples/data/results/node-d-cng.json`. The demo is six Linux containers and cannot
  host a Windows node, so a real measurement rides in as a sample that runs with the Go toolchain
  alone (the machine fingerprint was removed).

### Learned

- **The CNG on Windows 11 Pro 25H2 (build 26200) has `ML-DSA` and does not have `ML-KEM`.** Nine
  providers and fifty algorithms were observed. Signatures can go post-quantum; **TLS key exchange
  cannot** — that is this node's fact, and it is not generalized to other builds.
- **Provider names tell nodes apart not at all.** All nine observed are `Microsoft …` names, so the
  capability difference between nodes appears only in the algorithm list. That is the evidence behind
  adding the algorithm axis to the contract.
- **`dwClass` is an interface constant, not the operation bitmask used to request enumeration.** The
  values overlap (both have a 4), so 18 of 50 came back with an empty class and the five DH/ECDH
  entries were labelled `asymmetric-encryption` **instead of** `secret-agreement`. A rule that leaves
  the unknown blank does not save you: **overlapping values fail silently.** Classification buried
  inside an OS call cannot be caught without the real hardware — it was pulled out into a pure
  function and pinned to the measurement.
- **Adding one runtime means two places to render.** Had this been closed at the derived view, the
  file view and the inventory view would both have shipped **blank**. An observation that never
  reaches the screen is the same as one never written down.
- **CNG's FIPS mode cannot be known from an algorithm enumeration** — `fips_validation` is `unknown`.

### Fixed

- **Windows nodes hung on the hostname**(v0.1.0–v0.5.0; surfaced by the first Windows observation).

  **What was wrong** — machine fingerprinting only read `/etc/machine-id` and DMI. Those paths do not
  exist on Windows, so every field came back empty and the last-resort `fqdn` became the anchor.

  **What came out wrong** — the first measurement's `derived_from` was `fqdn`. **Rename the host and
  the same machine becomes a different node**, splitting its history. Linux nodes never showed this
  because they were already on `machine-id`.

  **What changes** — only the *source* of the fingerprint is split per OS; the rules stay in one
  place. Windows reads the registry's `MachineGuid` directly. `hardware_uuid` stays **empty** for now
  — it lives in SMBIOS, and what cannot be read is not invented.

## v0.5.0 — Aligning the module path with the repository address (2026-08-18)
**Goal** — let anyone consuming the contract start with a single `go get`, and make the documents and
the screen call the same thing by the same name. **CNG discovery moved back one slot** — unblocking a
contract nobody could fetch came first.

### Fixed

- **`go get` could not resolve the module, because its path did not match the repository**(v0.1.0–v0.4.0).

  **What was wrong** — `go.mod` declared `github.com/pqcota/pqcota`, and no repository lives at that
  address. `gen/` is committed precisely so that *"a consumer can use the contract types with `go get`
  alone"*, and the path was cancelling that.

  **What came out wrong** — consumers had to carry a `replace` line in their own `go.mod`
  **permanently**. The documentation described that workaround, so it was a known flaw — and settling
  for documenting it was the mistake. A newcomer only sees "module declares its path as …" and has no
  way to trace the cause.

  **What changes** — the path becomes `github.com/randyinthedev-hash/pqcota`. In Go a path change makes
  it a **new module**, so every import must move. Anyone on v0.4.0 or below drops the `replace` and
  fetches the new path. No signature or type changed ([compatibility policy, section 3④](docs/compatibility.md)).

- **`.gitignore` swallowed new `*.pb.go` files**(v0.1.0–v0.4.0). `*.pb.go` sat in the very block that
  says `gen/` is committed. The ten already tracked stay, but **adding a new proto would silently drop
  its generated code** — a consumer would meet a type that isn't there. The rule was removed.

- **A build binary was committed to the repository**(v0.4.0). `checkdocs` (3.3 MB, a macOS
  executable) sat tracked at the root. `make check-docs` builds into `build/`; one made by hand at the
  root had slipped in. Removed, and blocked in `.gitignore`.

- **A sample artifact had gone stale against the code**(v0.3.0–v0.4.0). The last line of the discovery
  view had changed, but `demo/expected-output/discover-view.txt` still carried the old sentence. The
  demo was re-run and the artifact recaptured.

### Built

- **The journey** (this document is no longer part of the repository) — one document that walks the whole way: preparation,
  observation, ingestion, querying, generation, application, rollback. The process rules
  and each stage's design covered its own inside, but nothing answered "in what order does what come out,
  from start to finish". It puts the three entrances (one node in place · many nodes over Ansible ·
  delegated CBOM intake from CI) and the single exit (a playbook) in one picture.

### Learned

- **The documents' vocabulary changed; the identifiers did not.** Words carried over from English were
  rewritten in Korean and the on-screen strings moved with them, but `procs.Attribution`,
  `pqcota-declare-attribution`, `pqcota_edge_attribution`, and `pkg/kernel/posture` were left alone.
  **The only thing a consumer has to change is the module path** — CLI names, table names, and package
  names are unchanged.


## v0.4.0 — a person fills what observation could not attribute (2026-08-12)
**Goal** — fill the place v0.3.0's automatic path cannot see by construction. The demo **missed 3 of 4
edges**, all for the same reason: short-lived connections — which is what batch jobs, health checks,
cron, and SSH all are.

### What was built

- **`pqcota-declare-attribution`** — imports a CSV (`node_id,dst,app_key`) as declarations. A row that
  does not identify an edge (any of the three empty) **stops rather than being guessed at** —
  attributing to the wrong app changes what gets acted on.
- **`pqcota_edge_attribution`** — where declarations live, **outside the node's snapshot timeline.**
  Ingest separates declarations out and routes them here without creating a snapshot. Declaring the same
  `(org, node_id, dst)` again overwrites — a declaration is something a person corrects, so it does not
  follow the append-only rule that observation does.
- **`AttributionOverlay`** — reads that store at query time and lays it over. What observation already
  filled stays untouched; only blanks are filled, shown as `@app(declared)`, with a line saying how many
  came from declarations.

### What was learned

- **Ingest must not patch the observed edge.** That looked simpler at first, but two things block it:
  ① `sign.Canonical` covers `ObservedEdge` including `app_key` (v0.3.0), so filling it at ingest makes
  **what is stored differ from what the collector signed** — and a declaration is not the collector's
  claim. ② When rules improve and results are recomputed from `raw_capture`, the recomputed and stored
  values diverge, and it stops being clear which is the original. **So storage stays separate and the
  screen joins them.**
- **The contract did not grow.** `app_key_kind`, added in v0.3.0, already answers "what does this key
  rest on", so `declared` simply joins `systemd-unit` and `exe-path`. Signatures are untouched too — one
  break in v0.3.0 was enough without a second right behind it.
- **`ObservedEdge.detection_method` must not be used for this.** It says *how the edge was observed*, not
  where the key came from. Putting `UNSPECIFIED` there would **blur the fact that the communication
  really was seen.**
- **Declarations had to be separated at the storage layer — filtering per view was not enough.** The first
  attempt put declarations on the same snapshot timeline and filtered them out on screen. Two demo runs
  showed two leaks: ① a declaration became the node's **latest snapshot**, so the default view showed
  *1 observed edge instead of 4* (observation appearing to have vanished), and ② history **lined the
  declaration up as a state change** (a node that had never had 0 assets and 1 edge). `-diff` would have
  been the third. **Filter per view and every new view leaks the same way** — so the storage was split.
- **`dst` already carries the port.** The contract defines `dst_addr` as `"ip:port"`, yet the CSV and the
  store key also held a port — writing the same fact twice means one of them can be wrong and the match
  fails silently.
- **In-memory tests cannot prove isolation** — the store objects differ to begin with. Only Postgres,
  where one table is shared, can measure it (TV-ATTR-7); without that counterpart, a green light reads
  as isolation.


## v0.3.0 — attributing edges to apps (2026-08-12)
**Goal** — carry observed communication past "somewhere on this server" and **all the way to the app**.
What a person acts on is an app, not a server.

### What was built

- **`ObservedEdge.app_key` and `app_key_kind`** — filled at capture time by correlating the socket inode
  from `/proc/net/tcp` against `/proc/*/fd`. The value has the same shape as asset attribution: systemd
  unit first, exe path otherwise.
- **`procs.AttributeRemote` and `Attributor`** — attribution happens **where the edge is seen**. Doing it
  after the capture window loses sockets that closed in between. Only the expensive fd scan is reused,
  for one second inside the window.
- **Attribution results in the completeness note** — the count and reasons for what was missed. The
  reasons are sorted: if their order wobbles, the same observation becomes a different snapshot through
  its content fingerprint, and history grows without anything having changed.
- **The inventory shows it** — `@app_key` on the edge line. What was missed is `@?`, not a blank, and if
  the basis was not a systemd unit, `(exe-path)` is shown alongside. The same value can deserve different
  trust.

### What was fixed

- **Completeness notes never reached the screen** (v0.1.0–v0.2.0).

  **What was wrong** — the note was printed only when `layers_missing` was non-empty. But notes that are
  not layer gaps do exist — netcap's warning when the capture window is cut short is one.

  **What came out wrong** — *"the capture window was cut short by a read error — this result does not
  represent the whole window"* **has never once appeared on screen.** Something written down honestly
  that never reaches its reader is the same as not writing it. This release's attribution reasons were
  about to land in the same place; writing the test is what exposed it.

### What was learned

- **Measuring on real hardware changed three things in the design.** ① File descriptors are inherited, so
  several processes hold one socket (three, measured) — taking the first PID found attributes the edge to
  the process that inherited it, not the one that opened it. Take the shallowest up the parent chain.
  ② A connection closed immediately is already gone by scan time — **attribution is best-effort.**
  ③ Reading another user's file descriptors takes more than `CAP_NET_RAW`.
- **An empty `app_key` means "could not attribute", not "no app".** Four distinct reasons: the socket
  closed, permission was missing, no stable key could be derived, or it was ambiguous. The rule this repo
  keeps for observation gaps carries over unchanged.
- **Ambiguity is not guessed.** When two apps talk to the same peer, the machine does not pick one.
  Attributing to the wrong app changes what gets acted on — worse than leaving it blank.
- **The demo missed 3 of 4 edges.** Its traffic is short-lived by construction, so that is close to a
  worst case, but short-lived connections themselves are not the exception. **The declared lane is now
  fixed as v0.4.0** — decided after measuring, so it is not speculative abstraction.
- **The signature range changed** — a contract field was added and `sign.Canonical` updated with it, so
  **signatures produced at v0.2.0 or earlier are invalid.** [Compatibility policy, section 2](docs/compatibility.md)
  is written for exactly this case, and before any real deployment is the cheapest time for it.
- **What had been deferred behind CNG was pulled forward.** The reason for deferring was "settle the
  app-pinning model after seeing both substrates, files and the registry" — but the axes were
  different. A substrate is a provisioning concept, where generated output is placed; pinning an app is
  discovery, matching a socket inode to a process. What changes on Windows is the *collection method*
  (`GetExtendedTcpTable`), not the way an app is pinned. And the materials were already here:
  `/proc/net/tcp` and `/proc/*/fd`, with netcap already running on that node. CNG, by contrast, needs
  real Windows hardware, and doing it first without that would add one more place like the v0.1.0
  `CngAxes` reservation — **schema present, never run**.


## v0.2.0 — moving the ingest path onto a many-users premise (2026-08-12)
**Goal** — fix the places where the inventory still ran on the assumption of one organization and one
execution. All six items apply **a principle this repo already keeps — drop something silently and it
reads as "absent" — to the ingest path.** A review from a consumer of the contract pointed at the spots.

### What was built

- **An organization axis** across six tables — `pqcota_snapshots` · `observations` ·
  `retention_events` · `provisioning_record` · `endpoint` · `profile`. **The store handle is bound to an
  organization**, so every query carries that condition and there is no way to drop it — nothing to
  remember per query means nothing to forget. `Nodes()` and `ByID()`, which used to sweep globally, came
  inside the organization without any interface change.
- **`pkg/org`** — the vocabulary for organization names. Lowercase, digits, hyphen, 2–64 characters (so
  `Acme` and `acme` cannot diverge); no empty organization; with `PQCOTA_REQUIRE_ORG=1` a store cannot be
  opened without one. `default` is **reserved** — it passes the shape rule, so leaving it open would let
  it be assigned as a real organization name and merge with single-organization-era data.
- **A guard on automatic DDL** — with `PQCOTA_AUTO_DDL=0` the schema is not created, and a missing schema
  is an error. This closes the case where a misdirected connection **created a fresh empty set of tables
  and wrote into them.**
- **A rejection history** (`pqcota_rejections`) — signature failures, unverified results, off-scope
  entries, and identity conflicts are recorded. The payload is not stored, only its canonical
  fingerprint: the store never holds unverified data, yet repeats can still be counted.
- **A mandatory signature mode** — with `PQCOTA_REQUIRE_SIGNATURE=1`, ingest **does not start** when there
  is no key to verify with. The report also counts `Unverified` separately: "verified and passed" and
  "there was no key to verify with" do not collapse into one number.
- **`sign.VerifyFrom`** — matches on `collector_id → public key`. The existing `Verify` tries **every**
  key it is handed, so a single list covering several collectors let a result that passed under any key
  arrive wearing any collector's name. Signatures now answer *who* produced this.
- **A `raw_capture` convention in the contract** — no file contents, packet payloads, or credentials.
  The field is free-form `bytes`, so the schema cannot enforce it; it is written down as a convention.
- **A [compatibility policy](docs/compatibility.md)** — five distinct faces: contract, signature, Go API,
  DB schema, mixed versions. So that "it is compatible" does not stay vague about which.

### What was fixed

- **Falling back to an in-memory store when Postgres could not be opened** (v0.1.0–v0.1.3,
  `pqcota-ingest` · `pqcota-cbom-ingest`).

  **What was wrong** — with `PQCOTA_DSN` set, a failure to connect or to prepare the schema printed one
  warning and **carried on with the in-memory store.** Supplying a DSN is a request for persistence, and
  that request was being silently cancelled.

  **What came out wrong** — the screen said **success.** The full "ingested: N accepted … N nodes
  observed" line printed normally, and the data vanished with the process. A failure that looks like a
  success. It surfaced while actually running `PQCOTA_AUTO_DDL=0` in this release: the schema was not to
  be created, there was no schema, and ingest reported success.

  **The fix** — if a DSN is given and the store cannot be opened, **stop.** The message that blamed an
  organization error on "Postgres connection failed" was corrected too.

### What was learned

- **Consumer code does not change by a single line.** The existing constructors stay, bound to
  `org.Default`, and new ones were added alongside. The `history.Store` interface is untouched — to ask
  about the organization, type-assert to `org.Scoped`. Single-organization users never meet the concept.
- **One migration was not idempotent.** In `pqcota_endpoint` and `pqcota_profile`, `node_id` was both the
  primary key and the upsert conflict target, so merely adding a column left **organization A's `web-01`
  still overwriting B's.** `ADD PRIMARY KEY` has no `IF NOT EXISTS`, so it runs conditionally on how many
  columns the current primary key has. Verified against real Postgres, run twice: existing rows are
  preserved as `default`, and the same `web-01` now coexists per organization.
- **An old binary can still write to the new schema — and that is the trap.** `DEFAULT` fills the
  organization column, so nothing blocks it, and a binary that knows nothing about organizations
  **writes silently into someone else's place.** The last (optional) migration step is therefore to drop
  the default, after which such an insert fails on `NOT NULL`. A loud failure instead of quiet
  contamination.
- **An in-memory isolation test does not prove isolation.** Separate objects cannot see each other by
  construction. A Postgres test that shares one table sits alongside it (`PQCOTA_TEST_DSN`).


## v0.1.3 — the collection timestamp was empty (2026-08-12)
**Goal** — fix one defect that had been there since v0.1.0. No functional change. It surfaced while a
downstream consumer was designing a per-result deduplication key.

### What was fixed

- **`Envelope.collected_at` was empty** (v0.1.0–v0.1.2 — four of the five places a result is built).

  **What was wrong** — only **one** place filled it: the openssl collector's gRPC service path. The jvm
  collector, the network collector, and the openssl **CLI path the demo actually uses**
  (`pqcota-nodescan` → `BuildResult`) emitted results with it left empty. Same collector, different
  provenance depending on which door the result came out of.

  **What came out wrong** — **nothing did.** The only reader of this value inside the repo is
  `sign.Canonical`, and the inventory's "when was this seen" comes from the ingest timestamp
  (`pqcota_observations.observed_at`). What was wrong is that **the signature was covering an empty
  field** — the collection time was inside the signed range, and what got signed was "we don't know
  when we looked".

  **When it would start coming out wrong** — the moment anything reads it. The jvm collector emits
  **one result per JVM**, so a receiver keying deduplication on `(collector_id, node_id, collected_at)`
  would **collapse several JVMs on one node into one.** It is latent, which is why the fix did not wait
  for a release.

  **Why it went unseen** — `collected_at` was the **only one of the Envelope's nine fields without a
  comment**. So the comment was fixed too: what the value means (not the ingest or output time), and
  that it **is filled on failed collections as well** — when the attempt happened is the basis of the
  gap record.

  **Signature compatibility** — `Canonical` reads the value out of the message, so **existing signatures
  remain valid**: an old result signed with a zero timestamp still canonicalizes to the same bytes. The
  contract change is comment-only, so `buf breaking` stays clean.

  **API compatibility** — no signature changed. The clock is a package variable (`var now = time.Now`)
  that tests swap out. Three regression tests, one per collector, hold the place.


## v0.1.2 — Putting reconciliation state in the vocabulary (2026-08-11)

`decision.proto` had the **conclusion** and the **lifecycle** of a verdict in the contract, but never
defined **what the verdict is about**. A comment pointed at `UNOBSERVED` while that value existed
nowhere in the contract ([#3](https://github.com/randyinthedev-hash/pqcota/issues/3)).

- **`ReconState` added** — `CONFIRMED` (declared ∩ observed), `UNDECLARED` (observed only = shadow),
  `UNOBSERVED` (declared only). **The reconciliation engine is not in this repository** — like
  `DecisionConclusion` and `FinalizedPlan`, only the schema lives here, so that consumer engines
  speak the same vocabulary.
- **`Decision.state` (field 10) added** — which state the verdict was made against. Without it a
  consumer receives a `conclusion` with no idea what it was about.

Purely additive — existing field numbers and types are untouched, so the `buf breaking` baseline holds.

---

## v0.1.1 — Making the contract consumable (2026-08-11)

**What was wrong** — the generated code (`gen/`) sat in `.gitignore`, so anyone trying to consume
the contract got no types from `go get`. `contracts/README.md` said the schemas were SSOT "so that
consumer engines speak the same vocabulary", yet that vocabulary could not be imported. The first
outside consumer surfaced it.

- **`gen/` is committed** — `go get` alone now gives you `commonv1`, `discoveryv1`, `inventoryv1`
  and `provisioningv1`. Hand-edited generated code is cut by the CI generate-drift check, which
  only now has anything to check.
- **buf pinned** (CI, 1.69.0) — with generated code committed, a tool version change could fail the
  drift check without any code change.
- How to consume it, and the module-path workaround, are written up in
  [contracts/README](https://github.com/randyinthedev-hash/pqcota-common/blob/main/contracts/README.md).

The contract itself (proto) did not change — the `buf breaking` baseline is untouched.

---

## v0.1.0 — First release (2026-08-11)

**Goal** — a **three-stage end-to-end** you can download and run. Per-arch static binaries and `SHA256SUMS` ship with the release; **signing** (ed25519) is deferred to a later release (see the roadmap above).

### What was built

- **Contract SSOT** — protobuf across 4 namespaces (`common` · `discovery` · `inventory` · `provisioning`), code generated with `make generate`.
- **Discovery** — three reference collectors. **openssl and jvm both start with a `/proc` sweep** — openssl for loaded libs, jvm enumerating running JVMs to attach to, distinguishing multiple JVMs per app. **network does not touch `/proc`**; it observes the wire passively through `AF_PACKET`. On top of those: a normalization pipeline (evidence · completeness map), history ingestion with ed25519 signing (every collector assertion is signed), and delegated CBOM intake.
- **Inventory** — central ingestion/query (Postgres), machine metadata (endpoints · profiles), app attribution, and **history browsing · snapshot detail · change diff** (`-history` · `-snapshot` · `-diff`).
- **Retention policy** — two-tier separation of observation records and snapshots (repeated observations of the same state don't grow storage, yet "when it was seen" is preserved) + pruning (`pqcota-prune`, dry-run by default · latest is inviolable · pruning is recorded).
- **Asset scope** — extends the node-registration gate to the asset level. Only the assets the user declared as managed are ingested, and the excluded count is reported (`pqcota-ingest -scope-assets`).
- **Provisioning generation** — the execution gate (finalized-only), taxonomy→config artifacts, apply/rollback Ansible playbooks (**L1/L2/L3**), before-state capture and rollback records.
- **L3 activation and restart** — the commands come from the plan's `activation` hooks (pre·activate·deactivate·restart), **written by the user**; the generator places them in the order that makes them safe (bring down → change → make referenced → restart), and rollback is the exact reverse. How to activate differs per environment, so **the tool does not guess**: an empty hook generates nothing, and what will not happen is reported.
- **CNG schema reservation** — adds `CRYPTO_RUNTIME_WIN_CNG` enum + `CngAxes` (oneof arm) to the contract (**not implemented** — the collector, normalization, and provisioning that fill it come in v0.2.0/v0.3.0 — **that was the plan at the time; they are now v0.4.0/v0.5.0, and the reason for the move is in the [roadmap](#roadmap--upcoming-releases-planned)**). This is the starting point of the staged rollout. What was confirmed is that **the contract has room for it** (purely additive — existing field numbers and types unchanged). Nothing has been run on real Windows, so this does not mean "CNG is supported".
- **Verification** — the demo's 6-stage end-to-end (the generated playbook is actually **applied, activated, and rolled back** on a real node), per-stage examples, all 172 tests green (level distribution), and a docs gate (`make check-docs` — links, anchors, stale scope claims, personal data).
- **Real-provider check (optional stage)** — with `DEMO_REAL_PROVIDER=1` the demo builds a real oqsprovider, deploys and activates it on an OpenSSL 3.0–3.4 node, and measures whether the capability **actually appeared**, via `openssl list` (ML-KEM KEMs 0 → 14; back to 0 after rollback). This check caught a defect in the config-file generation: the generated fragment lacked the top-level `openssl_conf = openssl_init`, so in environments that point `OPENSSL_CONF` at it, **the module was placed and the sha256 gate passed while the provider never loaded**. Fixed, with a regression test.

- **Releasing** — pushing a tag makes CI build per-arch static binaries (`linux-amd64`, `linux-arm64`) and `collector.jar`, then attach `SHA256SUMS`. Verify what you download with `sha256sum -c SHA256SUMS`.

### What was established

- **Minimum supported kernel = 3.2** (the floor the Go toolchain sets — it became this in 1.24 and has held since. Building needs Go 1.26.4, per `go.mod`). Nothing here needs anything newer; the one per-feature addition is `NSpid` (4.1) for JVM attach inside containers, and that falls back to the host PID. Table: [discovery/cmd — supported range](https://github.com/randyinthedev-hash/pqcota-discovery/blob/main/cmd/README.md).
- **Legacy verification done** — all three collectors ran on kernel **3.2** (Ubuntu 12.04) and **3.10** (CentOS 7.9) VMs. They work at the floor itself, and neither kernel has `NSpid`, so the host-PID fallback was exercised for real. 3.2 has no systemd, so app attribution by executable path was observed as well.

---

<!-- Add each new version as a new section above this line (newest on top). -->
