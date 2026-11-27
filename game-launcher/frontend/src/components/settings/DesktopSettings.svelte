<script>
    import { onMount } from 'svelte';
    import { t, localizeError } from '../../i18n.js';
    import { GetDesktopPreferences, SetCloseToTray, SetAutostart } from '../../../wailsjs/go/main/App.js';
    import Section from './Section.svelte';
    import { input } from './styles.js';

    let prefs, busy = false, error = '';
    onMount(async () => {
        try { prefs = await GetDesktopPreferences(); }
        catch (err) { error = localizeError(err); }
    });
    async function save(field, value) {
        busy = true; error = '';
        try {
            if (field === 'close_to_tray') await SetCloseToTray(value);
            else await SetAutostart(value);
            prefs = { ...prefs, [field]: value };
        } catch (err) {
            error = localizeError(err);
            prefs = { ...prefs };
        } finally { busy = false; }
    }
</script>

{#if prefs?.supported}
    <Section title={$t('desktop.title')}>
        <label class="flex items-center gap-3 text-sm text-slate-200">
            <input type="checkbox" checked={prefs.close_to_tray} disabled={busy}
                   on:change={e => { const value = e.currentTarget.checked; e.currentTarget.checked = prefs.close_to_tray; save('close_to_tray', value); }} class="w-4 h-4 accent-indigo-500"/>
            {$t('desktop.close_tray')}
        </label>
        <label class="mt-4 flex items-center gap-3 text-sm text-slate-200">
            <input type="checkbox" data-autostart checked={prefs.autostart !== 'off'} disabled={busy}
                   on:change={e => { const value = e.currentTarget.checked; e.currentTarget.checked = prefs.autostart !== 'off'; save('autostart', value ? 'tray' : 'off'); }} class="w-4 h-4 accent-indigo-500"/>
            {$t('desktop.autostart')}
        </label>
        {#if prefs.autostart !== 'off'}
            <select aria-label={$t('desktop.autostart')} value={prefs.autostart} disabled={busy}
                    on:change={e => { const value = e.currentTarget.value; e.currentTarget.value = prefs.autostart; save('autostart', value); }} class="ml-7 mt-2 {input}">
                <option value="tray">{$t('desktop.background')}</option>
                <option value="window">{$t('desktop.window')}</option>
            </select>
        {/if}
    </Section>
{/if}
{#if error}<p role="alert" class="text-sm text-rose-300">{error}</p>{/if}
