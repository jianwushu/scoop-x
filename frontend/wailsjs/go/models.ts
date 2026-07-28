export namespace config {
	
	export class Config {
	    scoopPath: string;
	    proxy: string;
	    autoUpdateCheck: boolean;
	    theme: string;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scoopPath = source["scoopPath"];
	        this.proxy = source["proxy"];
	        this.autoUpdateCheck = source["autoUpdateCheck"];
	        this.theme = source["theme"];
	    }
	}

}

export namespace history {
	
	export class Entry {
	    id: string;
	    action: string;
	    target: string;
	    version?: string;
	    timestamp: string;
	    success: boolean;
	
	    static createFrom(source: any = {}) {
	        return new Entry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.action = source["action"];
	        this.target = source["target"];
	        this.version = source["version"];
	        this.timestamp = source["timestamp"];
	        this.success = source["success"];
	    }
	}
	export class Page {
	    entries: Entry[];
	    total: number;
	    page: number;
	    pageSize: number;
	    totalPages: number;
	
	    static createFrom(source: any = {}) {
	        return new Page(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.entries = this.convertValues(source["entries"], Entry);
	        this.total = source["total"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.totalPages = source["totalPages"];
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
	
	export class DashboardStats {
	    installedCount: number;
	    updatableCount: number;
	    bucketCount: number;
	    recentActions: history.Entry[];
	
	    static createFrom(source: any = {}) {
	        return new DashboardStats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.installedCount = source["installedCount"];
	        this.updatableCount = source["updatableCount"];
	        this.bucketCount = source["bucketCount"];
	        this.recentActions = this.convertValues(source["recentActions"], history.Entry);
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
	export class RefreshResult {
	    installed: number;
	    updatable: number;
	    buckets: number;
	
	    static createFrom(source: any = {}) {
	        return new RefreshResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.installed = source["installed"];
	        this.updatable = source["updatable"];
	        this.buckets = source["buckets"];
	    }
	}

}

export namespace scoop {
	
	export class Bucket {
	    name: string;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new Bucket(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.source = source["source"];
	    }
	}
	export class InstalledPackage {
	    name: string;
	    version: string;
	    source: string;
	
	    static createFrom(source: any = {}) {
	        return new InstalledPackage(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.source = source["source"];
	    }
	}
	export class PackageDetail {
	    name: string;
	    version: string;
	    description: string;
	    homepage: string;
	    license: string;
	    installed: boolean;
	    updatable: boolean;
	    bucket: string;
	
	    static createFrom(source: any = {}) {
	        return new PackageDetail(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.description = source["description"];
	        this.homepage = source["homepage"];
	        this.license = source["license"];
	        this.installed = source["installed"];
	        this.updatable = source["updatable"];
	        this.bucket = source["bucket"];
	    }
	}
	export class SearchResult {
	    name: string;
	    version: string;
	    source: string;
	    description: string;
	    installed: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SearchResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.version = source["version"];
	        this.source = source["source"];
	        this.description = source["description"];
	        this.installed = source["installed"];
	    }
	}

}

