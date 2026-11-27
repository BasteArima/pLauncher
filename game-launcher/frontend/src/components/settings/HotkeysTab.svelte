<script>
    import { t, tr } from '../../i18n.js';
    import { btn } from './styles.js';
    import Section from './Section.svelte';
    import Icon from '../Icon.svelte';
    import HotkeyList from '../HotkeyList.svelte';
    import { hotkeys, hotkeyOverrides, hkLabel, resetAllHotkeys } from '../../lib/hotkeys.js';
    import { askConfirm } from '../../lib/ui.js';
    export let panicLabel = '';

    $: hkHint = $t('hk.edit_hint') + (hkLabel($hotkeys, 'help') ? ' ' + $t('hk.settings_hint', { key: hkLabel($hotkeys, 'help') }) : '');
    $: hkChanged = Object.keys($hotkeyOverrides).length > 0;
    async function resetAll() {
        if (await askConfirm({ title: tr('hk.reset_all'), message: tr('hk.reset_all_confirm'), confirmText: tr('hk.reset_all') })) resetAllHotkeys();
    }

</script>

<Section title={$t('hk.title')} hint={hkHint}>
    <HotkeyList {panicLabel} editable/>
    {#if hkChanged}
        <div class="mt-4 flex justify-end">
            <button on:click={resetAll} class="{btn} inline-flex items-center gap-2" data-hotkey-reset-all><Icon name="refresh" size={14}/>{$t('hk.reset_all')}</button>
        </div>
    {/if}
</Section>
