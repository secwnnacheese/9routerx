<!-- 9RouterX — derived from the work of https://github.com/yanstd888/ — port and modifications by the maintainers — https://t.me/aiclub_id -->
<script lang="ts">
  import Badge from '../../lib/ui/Badge.svelte'
  import Button from '../../lib/ui/Button.svelte'
  import Card from '../../lib/ui/Card.svelte'
  import { RefreshCw } from 'lucide-svelte'
  import { api, type StoredSession } from '../../api/client'
  import { t } from '../../lib/i18n.svelte'

  // Stored web sessions: provider/account metadata only; the session
  // material never leaves the server.

  let sessions = $state<StoredSession[]>([])
  let loaded = $state(false)
  let failed = $state(false)

  async function load() {
    try {
      const stored = await api.getSessions()
      sessions = stored.sessions ?? []
      loaded = true
      failed = false
    } catch {
      // Keep the last good lists on screen, like the other live views.
      failed = true
    }
  }

  $effect(() => {
    void load()
  })

  function formatWhen(rfc3339?: string): string {
    if (!rfc3339) return '—'
    const parsed = new Date(rfc3339)
    return Number.isNaN(parsed.getTime()) ? rfc3339 : parsed.toLocaleString()
  }
</script>

<div class="max-w-4xl mx-auto space-y-6">
  <Card>
    <div class="flex items-center justify-between gap-3">
      <div>
        <p class="text-xs font-medium text-text-muted uppercase tracking-wide">
          {t('Sessions')}
        </p>
        <p class="text-sm text-text-muted mt-1 leading-relaxed max-w-xl">
          {t(
            'The stored web sessions the executors replay. The session material never leaves the server: this page shows provider, account and timestamps only.'
          )}
        </p>
      </div>
      <Button variant="ghost" size="sm" onclick={() => void load()} title={t('Refresh')}>
        <RefreshCw class="h-4 w-4" aria-hidden="true" />
      </Button>
    </div>
  </Card>

  {#if failed && !loaded}
    <p class="text-[11px] text-text-muted border border-border-subtle rounded-lg px-3 py-2">
      {t('Could not load the sessions view — the last refresh failed.')}
    </p>
  {/if}

  <Card padding="md" class="space-y-3">
    <div class="flex items-center justify-between gap-3">
      <div>
        <p class="text-xs font-medium text-text-muted uppercase tracking-wide">
          {t('Stored sessions')}
        </p>
        <p class="text-[11px] text-text-subtle mt-1">
          {t('One row per provider account, sealed at rest by the credential vault.')}
        </p>
      </div>
      <Badge tone="info" size="sm">{sessions.length}</Badge>
    </div>
    {#if sessions.length === 0}
      <p class="text-[11px] text-text-muted">
        {t('No session stored. A web executor writes here when an account logs in.')}
      </p>
    {:else}
      <div class="overflow-x-auto">
        <table class="w-full text-[11px] text-text-muted">
          <thead class="text-text-subtle uppercase tracking-wide">
            <tr>
              <th class="text-left font-medium py-1 pr-3">{t('Provider')}</th>
              <th class="text-left font-medium py-1 pr-3">{t('Account')}</th>
              <th class="text-left font-medium py-1 pr-3">{t('Stored')}</th>
              <th class="text-left font-medium py-1">{t('Last validated')}</th>
            </tr>
          </thead>
          <tbody>
            {#each sessions as session (session.provider + '/' + session.accountId)}
              <tr class="border-t border-border-subtle">
                <td class="py-1.5 pr-3 text-text-main font-mono">{session.provider}</td>
                <td class="py-1.5 pr-3 font-mono">{session.accountId || '—'}</td>
                <td class="py-1.5 pr-3">{formatWhen(session.createdAt)}</td>
                <td class="py-1.5">{formatWhen(session.lastValidated)}</td>
              </tr>
            {/each}
          </tbody>
        </table>
      </div>
    {/if}
  </Card>
</div>
