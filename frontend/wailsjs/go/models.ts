export namespace config {
	
	export class Config {
	    // Go type: struct { MTU int "json:\"mtu\""; SenderType string "json:\"sender_type\"" }
	    network: any;
	    // Go type: struct { Title map[string]string "json:\"title\""; Width int "json:\"width\""; Height int "json:\"height\""; LogLevel string "json:\"log_level\""; Language string "json:\"language\"" }
	    app: any;
	    // Go type: struct { IP string "json:\"ip\""; Port int "json:\"port\""; FileSystem struct { RootDirectory string "json:\"root_directory\"" } "json:\"file_system\"" }
	    http: any;
	
	    static createFrom(source: any = {}) {
	        return new Config(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.network = this.convertValues(source["network"], Object);
	        this.app = this.convertValues(source["app"], Object);
	        this.http = this.convertValues(source["http"], Object);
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

