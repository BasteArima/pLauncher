export namespace launchfiles {
	
	export class FileInfo {
	    path: string;
	    name: string;
	    relative_path: string;
	    label: string;
	    label_key: string;
	    primary: boolean;
	    availability: string;
	
	    static createFrom(source: any = {}) {
	        return new FileInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.name = source["name"];
	        this.relative_path = source["relative_path"];
	        this.label = source["label"];
	        this.label_key = source["label_key"];
	        this.primary = source["primary"];
	        this.availability = source["availability"];
	    }
	}
	export class Candidates {
	    files: FileInfo[];
	    incomplete: boolean;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new Candidates(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.files = this.convertValues(source["files"], FileInfo);
	        this.incomplete = source["incomplete"];
	        this.reason = source["reason"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

}

export namespace main {
	
	export class DesktopPreferences {
	    supported: boolean;
	    close_to_tray: boolean;
	    autostart: string;
	
	    static createFrom(source: any = {}) {
	        return new DesktopPreferences(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.supported = source["supported"];
	        this.close_to_tray = source["close_to_tray"];
	        this.autostart = source["autostart"];
	    }
	}
	export class LauncherDownload {
	    state: string;
	    version: string;
	    done: number;
	    total: number;
	    speed: number;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new LauncherDownload(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.state = source["state"];
	        this.version = source["version"];
	        this.done = source["done"];
	        this.total = source["total"];
	        this.speed = source["speed"];
	        this.error = source["error"];
	    }
	}
	export class LauncherRelease {
	    version: string;
	    notes: string;
	    url: string;
	
	    static createFrom(source: any = {}) {
	        return new LauncherRelease(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.notes = source["notes"];
	        this.url = source["url"];
	    }
	}
	export class LauncherStartInfo {
	    discreet: boolean;
	    updated_to: string;
	    failed_update: string;
	
	    static createFrom(source: any = {}) {
	        return new LauncherStartInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.discreet = source["discreet"];
	        this.updated_to = source["updated_to"];
	        this.failed_update = source["failed_update"];
	    }
	}
	export class LauncherUpdate {
	    available: boolean;
	    can_install: boolean;
	    manual_reason: string;
	    current: string;
	    latest: string;
	    releases: LauncherRelease[];
	    page_url: string;
	    asset_url: string;
	    asset_name: string;
	    size: number;
	
	    static createFrom(source: any = {}) {
	        return new LauncherUpdate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.available = source["available"];
	        this.can_install = source["can_install"];
	        this.manual_reason = source["manual_reason"];
	        this.current = source["current"];
	        this.latest = source["latest"];
	        this.releases = this.convertValues(source["releases"], LauncherRelease);
	        this.page_url = source["page_url"];
	        this.asset_url = source["asset_url"];
	        this.asset_name = source["asset_name"];
	        this.size = source["size"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ManualGameChoice {
	    game_id: string;
	    url: string;
	    collection: parser.PornolabCollection;
	
	    static createFrom(source: any = {}) {
	        return new ManualGameChoice(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.game_id = source["game_id"];
	        this.url = source["url"];
	        this.collection = this.convertValues(source["collection"], parser.PornolabCollection);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MetadataApplyResult {
	    applied: boolean;
	    manual: boolean;
	    game_id: string;
	
	    static createFrom(source: any = {}) {
	        return new MetadataApplyResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.applied = source["applied"];
	        this.manual = source["manual"];
	        this.game_id = source["game_id"];
	    }
	}
	export class MissingGame {
	    id: string;
	    title: string;
	    cover_path: string;
	    old_path: string;
	    candidate: string;
	    duplicate_id: string;
	    duplicate_of: string;
	
	    static createFrom(source: any = {}) {
	        return new MissingGame(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.cover_path = source["cover_path"];
	        this.old_path = source["old_path"];
	        this.candidate = source["candidate"];
	        this.duplicate_id = source["duplicate_id"];
	        this.duplicate_of = source["duplicate_of"];
	    }
	}
	export class NameSuggestion {
	    title: string;
	    version: string;
	
	    static createFrom(source: any = {}) {
	        return new NameSuggestion(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.version = source["version"];
	    }
	}
	export class PrivacySettings {
	    has_pin: boolean;
	    locked: boolean;
	    idle_lock_min: number;
	    panic_enabled: boolean;
	    panic_mods: number;
	    panic_vk: number;
	    panic_label: string;
	    panic_action: string;
	    lock_on_panic: boolean;
	    blur_mode: string;
	    start_discreet: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PrivacySettings(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.has_pin = source["has_pin"];
	        this.locked = source["locked"];
	        this.idle_lock_min = source["idle_lock_min"];
	        this.panic_enabled = source["panic_enabled"];
	        this.panic_mods = source["panic_mods"];
	        this.panic_vk = source["panic_vk"];
	        this.panic_label = source["panic_label"];
	        this.panic_action = source["panic_action"];
	        this.lock_on_panic = source["lock_on_panic"];
	        this.blur_mode = source["blur_mode"];
	        this.start_discreet = source["start_discreet"];
	    }
	}

}

export namespace models {
	
	export class Collection {
	    id: string;
	    name: string;
	    type: string;
	    game_ids: string[];
	    tags: string[];
	    hidden: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Collection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.type = source["type"];
	        this.game_ids = source["game_ids"];
	        this.tags = source["tags"];
	        this.hidden = source["hidden"];
	    }
	}
	export class DiskStats {
	    bytes: number;
	    measured: number;
	    unknown: number;
	    missing: number;
	
	    static createFrom(source: any = {}) {
	        return new DiskStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.bytes = source["bytes"];
	        this.measured = source["measured"];
	        this.unknown = source["unknown"];
	        this.missing = source["missing"];
	    }
	}
	export class GameSource {
	    selected_title?: string;
	    source: string;
	    url: string;
	    last_version: string;
	
	    static createFrom(source: any = {}) {
	        return new GameSource(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.selected_title = source["selected_title"];
	        this.source = source["source"];
	        this.url = source["url"];
	        this.last_version = source["last_version"];
	    }
	}
	export class LaunchFile {
	    path: string;
	    label: string;
	
	    static createFrom(source: any = {}) {
	        return new LaunchFile(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.path = source["path"];
	        this.label = source["label"];
	    }
	}
	export class Game {
	    id: string;
	    title: string;
	    description: string;
	    version: string;
	    author: string;
	    engine: string;
	    languages: string[];
	    cover_path_tall: string;
	    cover_path: string;
	    cover_fit: string;
	    cover_pos: string;
	    cover_zoom: number;
	    cover_pos_tall: string;
	    cover_zoom_tall: number;
	    images: string[];
	    tags: string[];
	    exec_path: string;
	    exec_label: string;
	    launch_files: LaunchFile[];
	    folder_path: string;
	    favorite: boolean;
	    time_played: number;
	    added_at: number;
	    last_launched_at: number;
	    status: string;
	    rating: number;
	    notes: string;
	    notes_updated_at: number;
	    sources: GameSource[];
	    primary_source: string;
	    update_available: boolean;
	    update_version: string;
	    update_source: string;
	    last_checked_at: number;
	    update_found_at: number;
	    size_bytes: number;
	    size_checked_at: number;
	    folder_missing: boolean;
	    launch_missing: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Game(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.title = source["title"];
	        this.description = source["description"];
	        this.version = source["version"];
	        this.author = source["author"];
	        this.engine = source["engine"];
	        this.languages = source["languages"];
	        this.cover_path_tall = source["cover_path_tall"];
	        this.cover_path = source["cover_path"];
	        this.cover_fit = source["cover_fit"];
	        this.cover_pos = source["cover_pos"];
	        this.cover_zoom = source["cover_zoom"];
	        this.cover_pos_tall = source["cover_pos_tall"];
	        this.cover_zoom_tall = source["cover_zoom_tall"];
	        this.images = source["images"];
	        this.tags = source["tags"];
	        this.exec_path = source["exec_path"];
	        this.exec_label = source["exec_label"];
	        this.launch_files = this.convertValues(source["launch_files"], LaunchFile);
	        this.folder_path = source["folder_path"];
	        this.favorite = source["favorite"];
	        this.time_played = source["time_played"];
	        this.added_at = source["added_at"];
	        this.last_launched_at = source["last_launched_at"];
	        this.status = source["status"];
	        this.rating = source["rating"];
	        this.notes = source["notes"];
	        this.notes_updated_at = source["notes_updated_at"];
	        this.sources = this.convertValues(source["sources"], GameSource);
	        this.primary_source = source["primary_source"];
	        this.update_available = source["update_available"];
	        this.update_version = source["update_version"];
	        this.update_source = source["update_source"];
	        this.last_checked_at = source["last_checked_at"];
	        this.update_found_at = source["update_found_at"];
	        this.size_bytes = source["size_bytes"];
	        this.size_checked_at = source["size_checked_at"];
	        this.folder_missing = source["folder_missing"];
	        this.launch_missing = source["launch_missing"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PlaySession {
	    id: string;
	    game_id: string;
	    started_at: number;
	    duration_seconds: number;
	    interrupted: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PlaySession(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.game_id = source["game_id"];
	        this.started_at = source["started_at"];
	        this.duration_seconds = source["duration_seconds"];
	        this.interrupted = source["interrupted"];
	    }
	}
	export class WeekActivity {
	    start: number;
	    end: number;
	    seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new WeekActivity(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.start = source["start"];
	        this.end = source["end"];
	        this.seconds = source["seconds"];
	    }
	}
	export class GameSessions {
	    tracking_supported: boolean;
	    count: number;
	    longest_seconds: number;
	    history_since: number;
	    weeks: WeekActivity[];
	    latest: PlaySession[];
	
	    static createFrom(source: any = {}) {
	        return new GameSessions(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tracking_supported = source["tracking_supported"];
	        this.count = source["count"];
	        this.longest_seconds = source["longest_seconds"];
	        this.history_since = source["history_since"];
	        this.weeks = this.convertValues(source["weeks"], WeekActivity);
	        this.latest = this.convertValues(source["latest"], PlaySession);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class GameTime {
	    game_id: string;
	    seconds: number;
	
	    static createFrom(source: any = {}) {
	        return new GameTime(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.game_id = source["game_id"];
	        this.seconds = source["seconds"];
	    }
	}
	
	export class NamedCount {
	    name: string;
	    count: number;
	
	    static createFrom(source: any = {}) {
	        return new NamedCount(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.count = source["count"];
	    }
	}
	export class LibraryStats {
	    all_time_seconds: number;
	    month_seconds: number;
	    week_seconds: number;
	    history_since: number;
	    weeks: WeekActivity[];
	    top_games: GameTime[];
	    statuses: NamedCount[];
	    engines: NamedCount[];
	    disk: DiskStats;
	    updates: number;
	    no_cover: number;
	    no_source: number;
	
	    static createFrom(source: any = {}) {
	        return new LibraryStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.all_time_seconds = source["all_time_seconds"];
	        this.month_seconds = source["month_seconds"];
	        this.week_seconds = source["week_seconds"];
	        this.history_since = source["history_since"];
	        this.weeks = this.convertValues(source["weeks"], WeekActivity);
	        this.top_games = this.convertValues(source["top_games"], GameTime);
	        this.statuses = this.convertValues(source["statuses"], NamedCount);
	        this.engines = this.convertValues(source["engines"], NamedCount);
	        this.disk = this.convertValues(source["disk"], DiskStats);
	        this.updates = source["updates"];
	        this.no_cover = source["no_cover"];
	        this.no_source = source["no_source"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

export namespace parser {
	
	export class PornolabCandidate {
	    engine: string;
	    updated_at: string;
	    source: string;
	    url: string;
	    title: string;
	    author: string;
	    version: string;
	    year: string;
	    thumb: string;
	    score: number;
	    best: boolean;
	    index: number;
	    fallback_title: boolean;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new PornolabCandidate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.engine = source["engine"];
	        this.updated_at = source["updated_at"];
	        this.source = source["source"];
	        this.url = source["url"];
	        this.title = source["title"];
	        this.author = source["author"];
	        this.version = source["version"];
	        this.year = source["year"];
	        this.thumb = source["thumb"];
	        this.score = source["score"];
	        this.best = source["best"];
	        this.index = source["index"];
	        this.fallback_title = source["fallback_title"];
	        this.description = source["description"];
	    }
	}
	export class PornolabCollection {
	    candidates: PornolabCandidate[];
	    snapshot: string;
	    collection: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PornolabCollection(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.candidates = this.convertValues(source["candidates"], PornolabCandidate);
	        this.snapshot = source["snapshot"];
	        this.collection = source["collection"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SearchFailure {
	    source: string;
	    error: string;
	
	    static createFrom(source: any = {}) {
	        return new SearchFailure(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.source = source["source"];
	        this.error = source["error"];
	    }
	}
	export class SearchHit {
	    engine: string;
	    updated_at: string;
	    source: string;
	    url: string;
	    title: string;
	    author: string;
	    version: string;
	    year: string;
	    thumb: string;
	    score: number;
	    best: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SearchHit(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.engine = source["engine"];
	        this.updated_at = source["updated_at"];
	        this.source = source["source"];
	        this.url = source["url"];
	        this.title = source["title"];
	        this.author = source["author"];
	        this.version = source["version"];
	        this.year = source["year"];
	        this.thumb = source["thumb"];
	        this.score = source["score"];
	        this.best = source["best"];
	    }
	}
	export class SearchResult {
	    hits: SearchHit[];
	    failed: SearchFailure[];
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.hits = this.convertValues(source["hits"], SearchHit);
	        this.failed = this.convertValues(source["failed"], SearchFailure);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class Source {
	    name: string;
	    domain: string;
	
	    static createFrom(source: any = {}) {
	        return new Source(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.domain = source["domain"];
	    }
	}

}

