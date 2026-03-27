export namespace main {
	
	export class ServerInfo {
	    name: string;
	    address: string;
	    port: number;
	    protocol: string;
	    alive: boolean;
	    latency_ms: number;
	    tls: boolean;
	    uuid: string;
	    network: string;
	    security: number;
	    tls_verified: boolean;
	    raw: string;
	    flag: string;
	
	    static createFrom(source: any = {}) {
	        return new ServerInfo(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.address = source["address"];
	        this.port = source["port"];
	        this.protocol = source["protocol"];
	        this.alive = source["alive"];
	        this.latency_ms = source["latency_ms"];
	        this.tls = source["tls"];
	        this.uuid = source["uuid"];
	        this.network = source["network"];
	        this.security = source["security"];
	        this.tls_verified = source["tls_verified"];
	        this.raw = source["raw"];
	        this.flag = source["flag"];
	    }
	}

}

