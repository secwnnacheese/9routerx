---
title: Advanced Features
order: 13
section: Under the Hood
---

# Advanced Features

Three features in 9RouterX came from other projects. Where that happened, the
source is listed as a link at the end of each feature — you do not need to know
where something came from to use it.

Each feature below tells you **what it does** and **how to use it, step by step**.

---


## Security — vault, guardrails, and who may spend what

**Since:** v1.9.11 · **Source:** [mydisha/keirouter](https://github.com/mydisha/keirouter)

### What it does

Three controls that keep your credentials, your prompts, and your budget safe.
All three live on the **Security** page in the sidebar.

### Credential vault

Your provider credentials are stored sealed with AES-256-GCM encryption, and only
unsealed in memory when a request needs them. The database never holds a
plaintext copy.

**How to check it:** open **Security** and read the vault status card. It tells
you whether the vault is active and how many credentials it holds.

**Rotating the master key:** use **Rotate Master Key** on the same card, and type
the new key when asked. There is no confirmation dialog — the rotation happens
when you press it.

> Losing the master key loses every stored credential. Write it down somewhere
> safe before you rotate, and keep the old one until you have confirmed the new
> one works.

### Guardrails

Scans requests leaving and responses coming back for personal data and for
attempts to override your instructions.

**How to create a policy:**

1. Open **Security** and click **New Policy**.
2. Pick a **scope** — how wide the rule applies:

| Scope | Applies to |
|---|---|
| Global | Every request |
| Provider | One provider, e.g. `openai` |
| Model | One model id, e.g. `gpt-4o-mini` |
| Chain | One combo |
| API key | One client key |

3. Pick the **detectors** — what to look for:

| Detector | Finds |
|---|---|
| PII | Email addresses, IP addresses, national ID numbers, card and IBAN numbers |
| Prompt injection | Attempts to override instructions or exfiltrate data |
| Custom pattern | Your own regular expressions |

4. Pick the **action** — what happens on a match:

| Action | Result |
|---|---|
| Allow | Detect, but never act |
| Log only | Record the decision (default) |
| Warn | Record and warn |
| Mask | Redact the match before the request is sent |
| Block | Reject the request with `400` |

5. Save. The policy is live immediately.

**The kill switch.** The **Enforce guardrails** toggle at the top of the page
stops both the request and response scans without deleting your policies — so a
false positive that blocks real traffic can be switched off in one click, and
your configuration and audit trail survive. It defaults to **on**: a policy you
wrote is a decision you made, and it must not be silently ignored just because a
setting was never written.

**Reading the audit log.** Below the policy list, the log shows every decision
with its direction (request or response), severity, and what matched. It is
polled rather than streamed, so give it a moment after a request.

### Per-key limits and budgets

Rate limits, spending caps, and which models each key may use. These are
configured per key on the **API Keys** page, or in bulk through a plan.

**Full guide:** [Governance](governance.html)

---

## Plans — one template, many keys

**Since:** v1.9.11 · **Source:** [mydisha/keirouter](https://github.com/mydisha/keirouter)

### What it does

A plan is a saved set of limits you can attach to any number of API keys. Set the
limits once, apply the plan to ten keys, and all ten follow the same rules.
Change the plan later and every key on it follows.

Use it when you have keys for different purposes — one for yourself, one for a
teammate, one for a public demo — and want each to have its own ceiling without
configuring them one at a time.

### How to create a plan

1. Click **Plans** in the sidebar. If you do not see it, turn it on in
   [Settings](settings.html) → Sidebar.
2. Click **New Plan**.
3. Fill in the limits you want. **`0` means unlimited** for every number field —
   that is the same convention the API keys use.

| Field | What it limits |
|---|---|
| Name | What you call this plan |
| Description | Optional note to yourself |
| RPM | Requests per minute |
| TPM | Tokens per minute |
| Concurrency | Requests in flight at once |
| Budget (USD) | Spending cap for the period |
| Tokens | Token cap for the period |
| Period | When the budget resets — see below |
| Alert % | Percentage that raises a warning before the cap is hit |
| Hard cutoff | On = reject with `402` once the cap is reached (checked when a request starts, so a request already in flight can overshoot slightly). Off = warn only |
| Allowed models | Which models keys on this plan may use. Leave empty for all |

4. Save.

### The four periods

| Period | Resets |
|---|---|
| Daily | Every day at 00:00 UTC |
| Weekly | Every Monday at 00:00 UTC |
| Monthly | On the 1st at 00:00 UTC |
| Total | Never — a lifetime budget |

All reset times are UTC, regardless of your timezone.

### Attaching a plan to a key

1. Open **API Keys** in the sidebar.
2. Click the key you want, or create a new one.
3. Choose the plan from the **Plan** dropdown.
4. Save.

The key list shows how many keys use each plan, so you can see the blast radius
before changing one.

### How a key's limits are decided

Three layers, applied in order:

1. Start from zero — no limits.
2. Apply the key's plan, if it has one.
3. Apply the key's own settings, where they are set to something other than zero.

So a key with no plan and no overrides behaves exactly as it did before plans
existed. A key's own settings **override** its plan — set a value on the key and
that value wins.

**Model access is the exception.** A key's allowed-models list and its plan's list
are **combined**, not overridden — a key may add models, never remove them. That
is deliberate: a plan sets the floor, and a key can only widen it.

### Deleting a plan

A plan still attached to a key cannot be deleted — the gateway refuses with
`409` rather than leaving those keys with no limits at all, which would silently
remove their ceiling. Detach the keys first, then delete the plan.

### One correction

The port plan for this feature says it is incomplete — missing periods, alert
thresholds, and the spending cutoff. That is out of date. All three exist, and a
key past its budget with hard cutoff on is rejected with `402 budget_exhausted`.
The ceiling is checked when a request starts rather than continuously, so
requests already in flight when it is crossed still complete and the key can
overshoot by their cost.

**Full guide:** [Governance](governance.html)
