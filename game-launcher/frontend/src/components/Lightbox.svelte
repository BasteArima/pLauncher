<script>
    // Полноэкранный просмотр скриншотов. Сам обрабатывает клавиши (Esc, ←/→)
    // и боковые кнопки мыши; App на это время свои обработчики пропускает.
    import Icon from './Icon.svelte';
    import { t } from '../i18n.js';
    import { isEditableTarget } from '../lib/inputMenu.js';
    import { coverBlur, blurCls } from '../lib/privacy.js';
    import { mediaSrc } from '../lib/util.js';

    export let images = [];
    export let index = 0;
    export let onClose = () => {};

    // Картинка вписывается в окно целиком и растягивается до него, даже если сама меньше
    // (иначе маленький скриншот на весь экран выглядел мельче, чем в галерее страницы).
    let ratio = 0;
    $: fitStyle = ratio ? `width:min(calc(100cqw - 16rem), calc((100cqh - 8rem) * ${ratio}))` : '';

    function next(e) { if (e) e.stopPropagation(); index = (index + 1) % images.length; }
    function prev(e) { if (e) e.stopPropagation(); index = (index - 1 + images.length) % images.length; }

    function onKey(e) {
        if (e.key === 'Escape') { e.preventDefault(); onClose(); }
        else if (isEditableTarget(e.target)) return;
        else if (e.key === 'ArrowRight') { e.preventDefault(); next(); }
        else if (e.key === 'ArrowLeft') { e.preventDefault(); prev(); }
    }
    // Боковые кнопки мыши: 3 — «Назад» (закрыть), 4 — «Вперёд» (следующий)
    function onMouse(e) {
        if (e.button === 3) { e.preventDefault(); onClose(); }
        else if (e.button === 4) { e.preventDefault(); next(); }
    }
</script>

<svelte:window on:keydown={onKey} on:mousedown={onMouse}/>

<div data-lightbox style="container-type: size" class="absolute inset-0 bg-slate-900/95 backdrop-blur-md z-[95] flex items-center justify-center animate-fade-in" on:click={onClose}>
    <button type="button" data-lightbox-close aria-label={$t('titlebar.close')} title={$t('titlebar.close')}
            class="absolute top-3 right-7 w-11 h-11 grid place-items-center rounded-lg border border-white/30 bg-slate-800 text-slate-200 hover:bg-slate-700 hover:border-white/50 hover:text-white focus-visible:ring-2 focus-visible:ring-indigo-400 transition-colors"
            on:click|stopPropagation={onClose}><Icon name="x" size={28}/></button>

    <button type="button" aria-label={$t('detail.prev_image')} class="absolute left-0 top-0 bottom-0 w-32 flex items-center justify-start pl-8 group cursor-pointer" on:click={prev}>
        <span aria-hidden="true" class="text-white/30 group-hover:text-white text-7xl transition-colors drop-shadow-2xl">&#10094;</span>
    </button>

    <img src={mediaSrc(images[index])} alt="fullscreen" draggable="false" style={fitStyle}
         on:load={(e) => ratio = e.currentTarget.naturalWidth / e.currentTarget.naturalHeight || 0}
         class="{blurCls($coverBlur, 'self')} transition h-auto max-w-[calc(100cqw-16rem)] max-h-[calc(100cqh-8rem)] object-contain rounded-lg shadow-2xl border border-slate-700"
         on:click|stopPropagation/>

    <button type="button" aria-label={$t('detail.next_image')} class="absolute right-0 top-16 bottom-0 pb-16 w-32 flex items-center justify-end pr-8 group cursor-pointer" on:click={next}>
        <span aria-hidden="true" class="text-white/30 group-hover:text-white text-7xl transition-colors drop-shadow-2xl">&#10095;</span>
    </button>

    <div class="absolute bottom-6 text-slate-400 font-semibold tracking-widest bg-slate-900/80 px-4 py-1 rounded-full">
        {index + 1} / {images.length}
    </div>
</div>
