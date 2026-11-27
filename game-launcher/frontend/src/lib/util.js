// Общие хелперы UI (без состояния).
import { tr } from '../i18n.js';

// Ссылку из поиска передаём обычному парсеру; поддержку сайта проверяет бэкенд.
export function searchInputURL(value) {
    const text = (value || '').trim();
    if (/^https?:\/\//i.test(text)) return text;
    if (/^(?:[a-z0-9](?:[a-z0-9-]*[a-z0-9])?\.)+[a-z]{2,}(?::\d+)?(?:[/?#]\S*)?$/i.test(text)) return `https://${text}`;
    return '';
}

// URL обложки/скриншота (файлы отдаются бэкендом по /media/<путь>)
export function mediaSrc(p) {
    if (/^https?:\/\//i.test(p || '')) return p;
    return p ? `/media/${p.replaceAll('\\', '/')}` : '';
}

export function cardCover(game, shape) {
    return (shape === 'tall' && game.cover_path_tall) || game.cover_path;
}

export function gameMedia(game) {
    if (!game) return [];
    const media = [];
    if (game.cover_path) media.push({ src: game.cover_path, cover: game.cover_path_tall ? 'cover.wide' : 'detail.cover' });
    if (game.cover_path_tall) media.push({ src: game.cover_path_tall, cover: 'cover.tall' });
    for (const [shot, src] of (game.images || []).entries()) media.push({ src, shot });
    return media;
}

// CSS object-fit/object-position обложки игры
// Кадрирование обложки в карточках: режим (cover/contain/fill), точка фокуса и приближение.
// Зум — scale с центром в точке фокуса, так что увеличивается именно выбранная часть картинки.
// shape — форма карточки: 'wide' (16:9, ещё герой) или 'tall' (3:4). У вертикальной своя кадровка
// (cover_pos_tall + cover_zoom_tall); пока она не задана, вертикальная берёт кадровку широкой.
export const COVER_ZOOM_MAX = 3;
function coverFrame(g, shape) {
    const own = shape === 'tall' && g && g.cover_pos_tall;
    const pos = (own ? g.cover_pos_tall : g && g.cover_pos) || '50% 20%';
    const z = +(own ? g.cover_zoom_tall : g && g.cover_zoom) || 1;
    return { pos, zoom: Math.max(1, Math.min(COVER_ZOOM_MAX, z)) };
}
export function coverStyle(g, shape = 'wide') {
    const { pos, zoom } = coverFrame(g, shape);
    const fit = (g && g.cover_fit) || 'cover';
    return `object-fit:${fit};object-position:${pos}` + (zoom > 1 && fit !== 'fill' ? `;transform:scale(${zoom});transform-origin:${pos}` : '');
}
export function coverZoom(g, shape = 'wide') {
    return coverFrame(g, shape).zoom;
}

export function coverPosXY(g, shape = 'wide') {
    const p = coverFrame(g, shape).pos.split(' ');
    return { x: parseInt(p[0]) || 0, y: parseInt(p[1]) || 0 };
}

export function fmtPlaytime(min) {
    if (!min || min <= 0) return '';
    const h = Math.floor(min / 60), m = min % 60;
    return h ? tr('time.hm', { h, m }) : tr('time.m', { m });
}

// Размер в человекочитаемом виде: 1.4 ГБ / 820 МБ
export function fmtSize(bytes) {
    if (!bytes || bytes <= 0) return '';
    const units = ['size.b', 'size.kb', 'size.mb', 'size.gb', 'size.tb'];
    let i = 0, v = bytes;
    while (v >= 1024 && i < units.length - 1) { v /= 1024; i++; }
    const num = v >= 100 || i === 0 ? Math.round(v) : v.toFixed(1);
    return tr(units[i], { n: num });
}

// Сортировка списка игр по ключу (ключ передаётся аргументом — так Svelte видит зависимость)
export function sortGames(arr, key) {
    const a = [...arr];
    switch (key) {
        case 'title_asc':     a.sort((x, y) => (x.title || '').localeCompare(y.title || '')); break;
        case 'played_desc':   a.sort((x, y) => (y.last_launched_at || 0) - (x.last_launched_at || 0)); break;
        case 'playtime_desc': a.sort((x, y) => (y.time_played || 0) - (x.time_played || 0)); break;
        case 'added_asc':     a.sort((x, y) => (x.added_at || 0) - (y.added_at || 0)); break;
        case 'size_desc':     a.sort((x, y) => (y.size_bytes || 0) - (x.size_bytes || 0)); break;
        default:              a.sort((x, y) => (y.added_at || 0) - (x.added_at || 0)); // added_desc
    }
    return a;
}

// Svelte-action: событие clickoutside при клике вне элемента
export function clickOutside(node) {
    const handler = (e) => { if (!node.contains(e.target)) node.dispatchEvent(new CustomEvent('clickoutside')); };
    document.addEventListener('click', handler, true);
    return { destroy() { document.removeEventListener('click', handler, true); } };
}

// Безопасная работа с localStorage (в превью/приватном режиме может бросать)
export function lsGet(key, fallback = null) {
    try { const v = localStorage.getItem(key); return v == null ? fallback : v; } catch (e) { return fallback; }
}
export function lsSet(key, value) {
    try { localStorage.setItem(key, value); } catch (e) {}
}
export function lsJSON(key, fallback) {
    try { const v = JSON.parse(localStorage.getItem(key) || 'null'); return v == null ? fallback : v; } catch (e) { return fallback; }
}

// Скопировать текст в буфер с тостом
export async function copyText(text, label, notify) {
    if (!text) return;
    try {
        await navigator.clipboard.writeText(text);
        notify(tr('toast.copied', { label }), 'success');
    } catch (err) {
        notify(tr('toast.copy_fail'), 'error');
    }
}
