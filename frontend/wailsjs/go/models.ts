export namespace manager {
	
	export class GenerateRequest {
	    name: string;
	    projectKey: string;
	    fileStem: string;
	    alias: string;
	    storePassword: string;
	    keyPassword: string;
	    keyAlg: string;
	    keySize: number;
	    validityDays: number;
	    storeType: string;
	    dnameCN: string;
	    dnameOU: string;
	    dnameO: string;
	    dnameL: string;
	    dnameST: string;
	    dnameC: string;
	
	    static createFrom(source: any = {}) {
	        return new GenerateRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.projectKey = source["projectKey"];
	        this.fileStem = source["fileStem"];
	        this.alias = source["alias"];
	        this.storePassword = source["storePassword"];
	        this.keyPassword = source["keyPassword"];
	        this.keyAlg = source["keyAlg"];
	        this.keySize = source["keySize"];
	        this.validityDays = source["validityDays"];
	        this.storeType = source["storeType"];
	        this.dnameCN = source["dnameCN"];
	        this.dnameOU = source["dnameOU"];
	        this.dnameO = source["dnameO"];
	        this.dnameL = source["dnameL"];
	        this.dnameST = source["dnameST"];
	        this.dnameC = source["dnameC"];
	    }
	}
	export class ImportRequest {
	    sourcePath: string;
	    name: string;
	    projectKey: string;
	    alias: string;
	    storePassword: string;
	    keyPassword: string;
	
	    static createFrom(source: any = {}) {
	        return new ImportRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.sourcePath = source["sourcePath"];
	        this.name = source["name"];
	        this.projectKey = source["projectKey"];
	        this.alias = source["alias"];
	        this.storePassword = source["storePassword"];
	        this.keyPassword = source["keyPassword"];
	    }
	}
	export class Stats {
	    total: number;
	    valid: number;
	    expiring: number;
	    expired: number;
	    missing: number;
	
	    static createFrom(source: any = {}) {
	        return new Stats(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total = source["total"];
	        this.valid = source["valid"];
	        this.expiring = source["expiring"];
	        this.expired = source["expired"];
	        this.missing = source["missing"];
	    }
	}
	export class Overview {
	    certificates: store.Certificate[];
	    stats: Stats;
	    dataDir: string;
	    dbPath: string;
	    keytoolPath: string;
	    keytoolVersion: string;
	    keytoolError: string;
	    keytoolOverride: string;
	    expiringDays: number;
	    today: string;
	
	    static createFrom(source: any = {}) {
	        return new Overview(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.certificates = this.convertValues(source["certificates"], store.Certificate);
	        this.stats = this.convertValues(source["stats"], Stats);
	        this.dataDir = source["dataDir"];
	        this.dbPath = source["dbPath"];
	        this.keytoolPath = source["keytoolPath"];
	        this.keytoolVersion = source["keytoolVersion"];
	        this.keytoolError = source["keytoolError"];
	        this.keytoolOverride = source["keytoolOverride"];
	        this.expiringDays = source["expiringDays"];
	        this.today = source["today"];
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

export namespace store {
	
	export class Certificate {
	    id: number;
	    name: string;
	    projectKey: string;
	    fileStem: string;
	    storeFile: string;
	    propsFile: string;
	    alias: string;
	    storePassword: string;
	    keyPassword: string;
	    keyAlg: string;
	    keySize: number;
	    validityDays: number;
	    dnameCN: string;
	    dnameOU: string;
	    dnameO: string;
	    dnameL: string;
	    dnameST: string;
	    dnameC: string;
	    storeType: string;
	    serial: string;
	    sha1: string;
	    sha256: string;
	    sigAlg: string;
	    keyDesc: string;
	    certVersion: string;
	    subject: string;
	    issuer: string;
	    notBefore: string;
	    notAfter: string;
	    createdAt: string;
	    updatedAt: string;
	    status: string;
	    daysLeft: number;
	    fileExists: boolean;
	    propsExists: boolean;
	    absPath: string;
	    propsAbsPath: string;
	    propertiesContent: string;
	
	    static createFrom(source: any = {}) {
	        return new Certificate(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.projectKey = source["projectKey"];
	        this.fileStem = source["fileStem"];
	        this.storeFile = source["storeFile"];
	        this.propsFile = source["propsFile"];
	        this.alias = source["alias"];
	        this.storePassword = source["storePassword"];
	        this.keyPassword = source["keyPassword"];
	        this.keyAlg = source["keyAlg"];
	        this.keySize = source["keySize"];
	        this.validityDays = source["validityDays"];
	        this.dnameCN = source["dnameCN"];
	        this.dnameOU = source["dnameOU"];
	        this.dnameO = source["dnameO"];
	        this.dnameL = source["dnameL"];
	        this.dnameST = source["dnameST"];
	        this.dnameC = source["dnameC"];
	        this.storeType = source["storeType"];
	        this.serial = source["serial"];
	        this.sha1 = source["sha1"];
	        this.sha256 = source["sha256"];
	        this.sigAlg = source["sigAlg"];
	        this.keyDesc = source["keyDesc"];
	        this.certVersion = source["certVersion"];
	        this.subject = source["subject"];
	        this.issuer = source["issuer"];
	        this.notBefore = source["notBefore"];
	        this.notAfter = source["notAfter"];
	        this.createdAt = source["createdAt"];
	        this.updatedAt = source["updatedAt"];
	        this.status = source["status"];
	        this.daysLeft = source["daysLeft"];
	        this.fileExists = source["fileExists"];
	        this.propsExists = source["propsExists"];
	        this.absPath = source["absPath"];
	        this.propsAbsPath = source["propsAbsPath"];
	        this.propertiesContent = source["propertiesContent"];
	    }
	}

}

