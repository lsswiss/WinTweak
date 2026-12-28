export namespace main {
	
	export class CtxEntry {
	    key: string;
	    name: string;
	    where: string;
	    scope: string;
	    reg?: string;
	
	    static createFrom(source: any = {}) {
	        return new CtxEntry(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.key = source["key"];
	        this.name = source["name"];
	        this.where = source["where"];
	        this.scope = source["scope"];
	        this.reg = source["reg"];
	    }
	}
	export class tweakView {
	    id: string;
	    name: string;
	    desc: string;
	    rating: number;
	    admin: boolean;
	    action: boolean;
	    active: boolean;
	
	    static createFrom(source: any = {}) {
	        return new tweakView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.desc = source["desc"];
	        this.rating = source["rating"];
	        this.admin = source["admin"];
	        this.action = source["action"];
	        this.active = source["active"];
	    }
	}
	export class categoryView {
	    title: string;
	    tweaks: tweakView[];
	
	    static createFrom(source: any = {}) {
	        return new categoryView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.title = source["title"];
	        this.tweaks = this.convertValues(source["tweaks"], tweakView);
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
	export class opResult {
	    ok: boolean;
	    output: string;
	
	    static createFrom(source: any = {}) {
	        return new opResult(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.ok = source["ok"];
	        this.output = source["output"];
	    }
	}
	export class stateView {
	    admin: boolean;
	    categories: categoryView[];
	
	    static createFrom(source: any = {}) {
	        return new stateView(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.admin = source["admin"];
	        this.categories = this.convertValues(source["categories"], categoryView);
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
	
	export class windowInfo {
	    mode: string;
	    admin: boolean;
	
	    static createFrom(source: any = {}) {
	        return new windowInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.mode = source["mode"];
	        this.admin = source["admin"];
	    }
	}

}

