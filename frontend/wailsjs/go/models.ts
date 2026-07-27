export namespace model {
	
	export class AIConfig {
	    Endpoint: string;
	    Model: string;
	    Temperature: number;
	    MaxTokens: number;
	
	    static createFrom(source: any = {}) {
	        return new AIConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Endpoint = source["Endpoint"];
	        this.Model = source["Model"];
	        this.Temperature = source["Temperature"];
	        this.MaxTokens = source["MaxTokens"];
	    }
	}
	export class AppConfig {
	    Language: string;
	    AlwaysOnTop: boolean;
	    Hotkey: string;
	    MinimizeToTray: boolean;
	    RefineMode: string;
	
	    static createFrom(source: any = {}) {
	        return new AppConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Language = source["Language"];
	        this.AlwaysOnTop = source["AlwaysOnTop"];
	        this.Hotkey = source["Hotkey"];
	        this.MinimizeToTray = source["MinimizeToTray"];
	        this.RefineMode = source["RefineMode"];
	    }
	}
	export class DBConfig {
	    Path: string;
	
	    static createFrom(source: any = {}) {
	        return new DBConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.Path = source["Path"];
	    }
	}
	export class Config {
	    App: AppConfig;
	    AI: AIConfig;
	    DB: DBConfig;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.App = this.convertValues(source["App"], AppConfig);
	        this.AI = this.convertValues(source["AI"], AIConfig);
	        this.DB = this.convertValues(source["DB"], DBConfig);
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
	
	export class HistoryRecord {
	    id: string;
	    raw_input: string;
	    refined: string;
	    model_used: string;
	    // Go type: time
	    created_at: any;
	    tags: string;
	
	    static createFrom(source: any = {}) {
	        return new HistoryRecord(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.raw_input = source["raw_input"];
	        this.refined = source["refined"];
	        this.model_used = source["model_used"];
	        this.created_at = this.convertValues(source["created_at"], null);
	        this.tags = source["tags"];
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
	export class QAItem {
	    question: string;
	    answer: string;
	
	    static createFrom(source: any = {}) {
	        return new QAItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.question = source["question"];
	        this.answer = source["answer"];
	    }
	}
	export class RefineRequest {
	    raw_input: string;
	    mode: string;
	    image_base64s: string[];
	
	    static createFrom(source: any = {}) {
	        return new RefineRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.raw_input = source["raw_input"];
	        this.mode = source["mode"];
	        this.image_base64s = source["image_base64s"];
	    }
	}
	export class RefineResponse {
	    refined: string;
	    questions?: QAItem[];
	    history_id?: string;
	
	    static createFrom(source: any = {}) {
	        return new RefineResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.refined = source["refined"];
	        this.questions = this.convertValues(source["questions"], QAItem);
	        this.history_id = source["history_id"];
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

