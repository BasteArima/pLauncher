<script>
    // Блок «Метаданные» на странице игры: ссылки по площадкам, проверка обновлений
    // и загрузка данных по ссылке через парсер.
    import { onDestroy, onMount, tick } from 'svelte';
    import { t, tr } from '../i18n.js';
    import { showToast } from '../lib/ui.js';
    import Icon from './Icon.svelte';
    import FindByName from './FindByName.svelte';
    import CollectionChoices from './CollectionChoices.svelte';
    import { collectionChoices, collectionError, isPornolab, releaseURL, forgetManual } from '../lib/collectionChoices.js';
    import { searchResults } from '../lib/smartLists.js';
    import { clickOutside, searchInputURL } from '../lib/util.js';
    import { OpenURL, CheckGameUpdates, CheckSourceUpdate, ResolvePornolabCollection, GetF95SessionStatus, SignInF95, SignOutF95 } from '../../wailsjs/go/main/App.js';

    export let game;
    export let supportedSources = [];
    export let parsing = false;
    export let onParse = async (url) => {};             // распарсить ссылку в эту игру
    export let onReload = async () => {};
    export let prominent = false;                       // игра без информации: крупный блок «Найти информацию»

    export let onPreview = async (hit, version) => {};
    export let onDismiss = () => {};
    let tab = prominent || $searchResults[game?.id] ? 'name' : 'link';
    let parseUrl = '';
    let query = '';
    let showSources = false;
    let checking = false;
    let f95Status = '', f95Busy = false, f95Retry = false;
    let choices = null, choiceURL = '', choosing = 0, resolving = false, choiceError = '';
    let alive = true, request = 0, cachedChoice = null;
    const current = ticket => alive && request === ticket && tab === 'link';
    onDestroy(() => { alive = false; request++; });
    onMount(() => { refreshF95(); });
    $: if ($collectionChoices[game.id] && $collectionChoices[game.id] !== cachedChoice) {
        cachedChoice = $collectionChoices[game.id];
        choices = cachedChoice.collection; choiceURL = parseUrl = cachedChoice.url; tab = 'link';
    }
    function cancelChoiceRequest() { request++; resolving = false; choosing = 0; }
    function editLink() { cancelChoiceRequest(); choices = null; choiceError = ''; f95Retry = false; }

    export async function reselect(url, err = '') {
        cancelChoiceRequest(); tab = 'link'; parseUrl = releaseURL(url);
        const ticket = request + 1;
        await resolveLink(parseUrl, false, true, err);
        if (current(ticket)) { await tick(); if (current(ticket)) document.querySelector('[data-collection-results]')?.scrollIntoView({ block: 'center' }); }
    }
    export async function submitLink(url) {
        parseUrl = url; tab = 'link'; await submit();
    }
    async function resolveLink(url, refresh, forceChoice = false, err = '') {
        const ticket = ++request;
        resolving = true; choices = null; choiceURL = url; choiceError = err;
        try {
            const result = await ResolvePornolabCollection(game.id, url, refresh);
            if (!current(ticket)) return;
            choices = result;
            const fragment = new URL(url).hash.slice(1);
            const selected = new URLSearchParams(fragment).get('game');
            if (!forceChoice && selected !== null) {
                const source = (game.sources || []).find(s => s.url === url);
                const norm = title => (title || '').toLowerCase().trim().replace(/\s+/g, ' ');
                const matches = source
                    ? result.candidates.filter(c => source.selected_title && norm(c.title) === norm(source.selected_title))
                    : result.candidates.filter(c => String(c.index) === selected);
                if (matches.length === 1 && (!source || !matches[0].fallback_title)) {
                    resolving = false; await choose(matches[0]); return;
                }
                choiceError = '[parse.collection_game_missing]'; return;
            }
            if (!forceChoice && !result.collection) {
                choices = null;
                if (await onParse(url) && current(ticket)) { parseUrl = ''; forgetManual(game.id); }
            }
        } catch (error) { if (current(ticket)) {
            if (collectionError(error) && new URL(url).hash) await reselect(url, error);
            else choiceError = error;
        } }
        finally { if (current(ticket)) resolving = false; }
    }
    async function choose(hit) {
        if (choosing || resolving) return;
        const ticket = ++request;
        choosing = hit.index;
        const selection = { url: choiceURL, snapshot: choices.snapshot, index: hit.index };
        try {
            await onPreview({ ...hit, source: 'Pornolab', selection,
                isCurrent: () => current(ticket),
                onReselect: err => reselect(selection.url, err),
                onSaved: () => { if (alive) { choices = null; parseUrl = ''; choiceError = ''; } },
            }, '');
        } finally { if (current(ticket)) choosing = 0; }
    }

    // При переключении на другую игру очищаем инпут парсера
    let lastId = game && game.id;
    $: if (game && game.id !== lastId) { lastId = game.id; parseUrl = ''; tab = prominent || $searchResults[game.id] ? 'name' : 'link'; }

    $: activeSources = (game.sources || []).filter(s => s.url);
    $: f95URL = threadURL(parseUrl);
    $: signInToImport = f95URL && f95Status === 'guest';
    $: showF95 = f95Status && (f95URL || (!parseUrl.trim() && activeSources.some(s => s.source === 'F95zone')));

    function threadURL(raw) {
        try {
            const u = new URL(searchInputURL(raw) || raw.trim());
            return !u.username && !u.password && ['f95zone.to', 'www.f95zone.to'].includes(u.host) &&
                /^\/threads\/(?:[^/]+\.)?\d+(?:\/|$)/.test(u.pathname) ? u.href : '';
        } catch (_) { return ''; }
    }

    async function refreshF95() {
        try {
            const status = await GetF95SessionStatus();
            if (alive) f95Status = status;
        } catch (_) { /* Guest import is available even if the browser status is unavailable. */ }
    }

    function switchTab(next) {
        if (next === tab) return;
        cancelChoiceRequest();
        if (next === 'link') {
            const url = searchInputURL(query);
            if (url && url !== parseUrl) { editLink(); parseUrl = url; }
        }
        tab = next;
    }

    async function parseSearchLink(url) {
        parseUrl = url;
        tab = 'link';
        await submit();
    }

    async function submit() {
        const url = threadURL(parseUrl);
        if (url && f95Status === 'guest') {
            await changeF95Session(false, url);
            return;
        }
        await parse();
    }

    async function parse() {
        if (!parseUrl.trim() || parsing || f95Busy || resolving || choosing) return;
        const url = searchInputURL(parseUrl) || parseUrl.trim();
        if (isPornolab(url)) { await resolveLink(url, true); return; }
        const ticket = ++request;
        const ok = await onParse(url);
        if (!current(ticket)) return;
        if (threadURL(url)) {
            await refreshF95();
            if (!current(ticket)) return;
            f95Retry = !ok && f95Status === 'connected';
        }
        if (ok) parseUrl = '';
    }

    async function changeF95Session(signOut = false, url = f95URL) {
        if (f95Busy || parsing || resolving || choosing) return;
        const ticket = ++request;
        f95Busy = true;
        let signedIn = false;
        try {
            if (signOut) await SignOutF95();
            else signedIn = await SignInF95(`F95zone · ${tr('meta.f95_sign_in')}`);
            await refreshF95();
        } catch (err) {
            if (alive) showToast(tr('toast.meta_fail', { err }), 'error');
        } finally {
            f95Busy = false;
        }
        if (signedIn && current(ticket)) {
            f95Retry = false;
            if (url && threadURL(parseUrl) === url) await parse();
        }
    }

    async function runCheck(fn, url) {
        if (checking) return;
        cancelChoiceRequest();
        const ticket = request;
        const stillCurrent = () => alive && request === ticket;
        checking = true;
        try {
            const g = await fn();
            if (!stillCurrent()) return;
            await onReload();
            if (!stillCurrent()) return;
            showToast(g && g.update_available ? tr('toast.update_found', { v: g.update_version }) : tr('toast.update_none'), 'success');
        } catch (err) { if (stillCurrent() && collectionError(err) && url) await reselect(url, err); else if (stillCurrent()) showToast(tr('toast.update_fail', { err }), 'error'); }
        finally { checking = false; }
    }
    const checkGame = () => runCheck(() => CheckGameUpdates(game.id), activeSources.find(s => s.source === game.primary_source)?.url || activeSources[0]?.url);
    const checkSource = (platform) => runCheck(() => CheckSourceUpdate(game.id, platform), activeSources.find(s => s.source === platform)?.url);
</script>

<div class="metadata-panel rounded-2xl border p-5 {prominent ? 'bg-slate-900/60 border-white/10 p-6 mb-9' : 'bg-slate-900/60 border-white/5'}">
    <div class="metadata-header mb-5">
        {#if prominent}
            <h3 class="metadata-title text-xl font-bold text-white">{$t('meta.find_title')}</h3>
        {:else}
            <div class="metadata-heading flex items-center gap-2 relative">
                <h3 class="metadata-label text-xs font-bold text-slate-400 uppercase tracking-wider">{$t("meta.title")}</h3>
                <button on:click={() => showSources = !showSources} title={$t("meta.sources")}
                        class="shrink-0 w-5 h-5 rounded-full flex items-center justify-center text-[11px] bg-white/5 hover:bg-white/10 text-slate-300 transition-colors">?</button>
                {#if showSources}
                    <div class="absolute left-0 top-7 z-20 w-64 glass-strong rounded-xl shadow-2xl p-3 animate-fade-in" use:clickOutside on:clickoutside={() => showSources = false}>
                        <div class="text-[10px] font-bold text-slate-400 uppercase tracking-widest mb-2">{$t("meta.sources")}</div>
                        <div class="flex flex-col gap-1.5">
                            {#each supportedSources as s}
                                <div class="flex items-center justify-between gap-2 text-sm">
                                    <span class="text-slate-200">{s.name}</span>
                                    <span class="text-[11px] text-slate-500 font-mono truncate">{s.domain}</span>
                                </div>
                            {/each}
                        </div>
                        <p class="text-[11px] text-slate-500 mt-2 pt-2 border-t border-white/10">{$t("meta.sources_hint")}</p>
                    </div>
                {/if}
            </div>
        {/if}
        <div class="metadata-tabs flex gap-1 p-1 rounded-xl bg-slate-950" role="group" aria-label={$t('meta.find_title')}>
            <button data-find-tab="name" aria-pressed={tab === 'name'} on:click={() => switchTab('name')}
                    class="px-3 py-2 text-sm rounded-lg transition {tab === 'name' ? 'bg-slate-800 text-white' : 'text-slate-400 hover:text-white'}">{$t('find.tab_name')}</button>
            <button data-find-tab="link" aria-pressed={tab === 'link'} on:click={() => switchTab('link')}
                    class="px-3 py-2 text-sm rounded-lg transition {tab === 'link' ? 'bg-slate-800 text-white' : 'text-slate-400 hover:text-white'}">{$t('find.tab_link')}</button>
        </div>
    </div>
    {#if activeSources.length}
        <div class="flex flex-wrap gap-2 mb-3">
            {#each activeSources as s}
                <span class="flex items-center rounded-full bg-white/5 ring-1 ring-white/10 overflow-hidden text-sm">
                    <button on:click={() => OpenURL(s.url)} title={s.url}
                            class="px-3 py-1 text-slate-200 hover:bg-white/10 transition-colors">
                        {#if s.source === game.primary_source}<span class="text-amber-400" title={$t("edit.primary_source")}>★</span> {/if}{s.source} ↗
                    </button>
                    <button on:click={() => { editLink(); parseUrl = s.url; tab = 'link'; }} title={$t("meta.use_for_parse")}
                            class="px-2 py-1 text-slate-400 hover:bg-white/10 hover:text-indigo-300 border-l border-white/10 transition-colors"><Icon name="download" size={13}/></button>
                    <button data-check-source={s.source} on:click={() => checkSource(s.source)} disabled={checking} title={$t("meta.check_source")}
                            class="px-2 py-1 text-slate-400 hover:bg-white/10 hover:text-amber-300 border-l border-white/10 transition-colors disabled:opacity-50"><Icon name="refresh" size={13}/></button>
                </span>
            {/each}
        </div>
        <button on:click={checkGame} disabled={checking}
                class="mb-3 text-sm font-semibold text-amber-300 hover:text-amber-200 disabled:opacity-50">
            {checking ? $t('meta.checking') : $t('meta.check_updates')}
        </button>
    {/if}
    <div class:hidden={tab !== 'name'}><FindByName {game} {onPreview} bind:query active={tab === 'name'} onLink={parseSearchLink}/></div>
    <div class:hidden={tab !== 'link'}>
    <div class="flex gap-3">
        <input data-find-link type="text" bind:value={parseUrl} on:input={editLink} placeholder={$t("meta.url_ph")}
               on:keydown={(e) => { if (e.key === 'Enter') submit(); }}
               class="flex-1 min-w-0 bg-slate-950 border border-white/10 text-white rounded-lg px-4 py-2.5 focus:outline-none focus:ring-2 focus:ring-indigo-400/40 transition-all"/>
        <button data-find-parse data-f95-sign-in={signInToImport ? '' : undefined} on:click={submit}
                disabled={parsing || f95Busy || resolving || !!choosing || !parseUrl} class="bg-indigo-500 hover:bg-indigo-400 text-white font-semibold py-2.5 px-6 rounded-lg transition-colors disabled:opacity-50 disabled:cursor-not-allowed">
            {parsing || resolving ? $t('meta.downloading') : signInToImport ? $t('meta.f95_sign_in_import') : prominent ? $t('meta.get_info') : $t('meta.update')}
        </button>
    </div>
    {#if showF95}
        <div data-f95-session class="mt-3 flex flex-wrap items-center gap-x-3 gap-y-2 rounded-lg border border-white/10 bg-white/[.025] px-3 py-2.5">
            <Icon name={f95Status === 'connected' ? 'check' : 'lock'} size={16}
                  class={f95Status === 'connected' ? 'text-emerald-400' : 'text-indigo-300'}/>
            <div class="flex-1 min-w-[10rem]">
                <div class="text-sm text-slate-200 font-medium">
                    {f95Status === 'connected' ? $t('meta.f95_connected') : 'F95zone'}
                </div>
                {#if f95Busy}
                    <div class="text-xs text-slate-400" aria-live="polite">{$t('meta.f95_waiting')}</div>
                {:else if f95Status === 'guest'}
                    <div class="text-xs text-slate-400">{$t('meta.f95_help')}</div>
                {/if}
            </div>
            {#if (f95Status === 'guest' && !signInToImport) || f95Retry}
                <button data-f95-sign-in on:click={() => changeF95Session()} disabled={f95Busy || parsing || resolving || !!choosing}
                        class="px-3 py-1.5 rounded-md bg-indigo-500/20 text-indigo-200 hover:bg-indigo-500/30 text-sm font-medium disabled:opacity-50">
                    {f95Retry ? $t('meta.f95_reconnect') : $t('meta.f95_sign_in')}
                </button>
            {/if}
            {#if f95Status === 'connected'}
                <button data-f95-sign-out on:click={() => changeF95Session(true)} disabled={f95Busy || parsing || resolving || !!choosing}
                        class="text-sm text-slate-400 hover:text-white disabled:opacity-50 px-2 py-1.5">{$t('meta.f95_sign_out')}</button>
            {/if}
        </div>
    {/if}
    {#if choiceError}<p data-collection-error role="alert" class="text-sm text-rose-300 mt-3">{$t('toast.error', { err: choiceError })}</p>{/if}
    {#if resolving}<p data-collection-loading class="text-sm text-slate-400 mt-4" aria-live="polite">{$t('meta.downloading')}</p>
    {:else if choices}<CollectionChoices candidates={choices.candidates || []} {choosing} onChoose={choose}/>{/if}
    </div>
    {#if prominent}
        <button data-find-dismiss on:click={onDismiss} class="mt-4 text-xs text-slate-400 hover:text-white underline underline-offset-4">{$t('find.dismiss')}</button>
    {/if}
</div>

<style>
    .metadata-panel { container-type: inline-size; }
    .metadata-header { display: grid; grid-template-columns: minmax(0, 1fr) auto; align-items: center; gap: 12px; }
    .metadata-heading { min-width: 0; }
    .metadata-tabs button { white-space: nowrap; }
    /* Card width changes independently of the window when the detail columns wrap. */
    @container (max-width: 600px) {
        .metadata-header { gap: 8px; }
        .metadata-title { font-size: 16px; line-height: 24px; }
        .metadata-label { font-size: 11px; letter-spacing: 0; }
        .metadata-tabs { gap: 2px; padding: 3px; }
        .metadata-tabs button { font-size: 12px; padding-left: 8px; padding-right: 8px; }
    }
</style>
