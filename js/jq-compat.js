// jq compatibility layer for JavaScript evaluations
// Provides jq-like functions for JavaScript environments

// Core jq functions
function map(arr, fn) {
    if (!Array.isArray(arr)) return arr;
    return arr.map(fn);
}

function select(arr, predicate) {
    if (!Array.isArray(arr)) return arr;
    return arr.filter(predicate);
}

function keys(obj) {
    if (Array.isArray(obj)) {
        return obj.map((_, i) => i);
    }
    if (typeof obj === 'object' && obj !== null) {
        return Object.keys(obj);
    }
    return [];
}

function values(obj) {
    if (Array.isArray(obj)) {
        return obj;
    }
    if (typeof obj === 'object' && obj !== null) {
        return Object.values(obj);
    }
    return [];
}

function length(obj) {
    if (Array.isArray(obj) || typeof obj === 'string') {
        return obj.length;
    }
    if (typeof obj === 'object' && obj !== null) {
        return Object.keys(obj).length;
    }
    return 0;
}

function type(obj) {
    if (obj === null) return 'null';
    if (Array.isArray(obj)) return 'array';
    if (obj instanceof Date) return 'date';
    return typeof obj;
}

function empty(obj) {
    return [];
}

function reverse(arr) {
    if (!Array.isArray(arr)) return arr;
    return [...arr].reverse();
}

function sort(arr) {
    if (!Array.isArray(arr)) return arr;
    return [...arr].sort();
}

function sort_by(arr, keyFn) {
    if (!Array.isArray(arr)) return arr;
    return [...arr].sort((a, b) => {
        const aVal = typeof keyFn === 'function' ? keyFn(a) : a[keyFn];
        const bVal = typeof keyFn === 'function' ? keyFn(b) : b[keyFn];

        if (aVal < bVal) return -1;
        if (aVal > bVal) return 1;
        return 0;
    });
}

function group_by(arr, keyFn) {
    if (!Array.isArray(arr)) return arr;
    const groups = arr.reduce((acc, item) => {
        const key = typeof keyFn === 'function' ? keyFn(item) : item[keyFn];
        (acc[key] = acc[key] || []).push(item);
        return acc;
    }, {});
    return Object.values(groups);
}

function unique(arr) {
    if (!Array.isArray(arr)) return arr;
    return [...new Set(arr)];
}

function unique_by(arr, keyFn) {
    if (!Array.isArray(arr)) return arr;
    const seen = new Set();
    return arr.filter(item => {
        const key = typeof keyFn === 'function' ? keyFn(item) : item[keyFn];
        if (seen.has(key)) {
            return false;
        }
        seen.add(key);
        return true;
    });
}

function flatten(arr, depth = 1) {
    if (!Array.isArray(arr)) return arr;
    return arr.flat(depth);
}

function has(obj, key) {
    if (typeof obj !== 'object' || obj === null) return false;
    return key in obj;
}

function in_array(arr, value) {
    if (!Array.isArray(arr)) return false;
    return arr.includes(value);
}

function contains(arr, value) {
    return in_array(arr, value);
}

function startswith(str, prefix) {
    if (typeof str !== 'string') return false;
    return str.startsWith(prefix);
}

function endswith(str, suffix) {
    if (typeof str !== 'string') return false;
    return str.endsWith(suffix);
}

function split(str, separator) {
    if (typeof str !== 'string') return [str];
    return str.split(separator);
}

function join(arr, separator = '') {
    if (!Array.isArray(arr)) return arr;
    return arr.join(separator);
}

function ltrimstr(str, prefix) {
    if (typeof str !== 'string') return str;
    if (str.startsWith(prefix)) {
        return str.slice(prefix.length);
    }
    return str;
}

function rtrimstr(str, suffix) {
    if (typeof str !== 'string') return str;
    if (str.endsWith(suffix)) {
        return str.slice(0, -suffix.length);
    }
    return str;
}

function tostring(obj) {
    if (typeof obj === 'string') return obj;
    if (typeof obj === 'number' || typeof obj === 'boolean') return String(obj);
    if (obj === null) return 'null';
    if (obj === undefined) return 'undefined';
    return JSON.stringify(obj);
}

function tonumber(obj) {
    if (typeof obj === 'number') return obj;
    if (typeof obj === 'string') {
        const num = Number(obj);
        return isNaN(num) ? null : num;
    }
    return null;
}

function min(arr) {
    if (!Array.isArray(arr) || arr.length === 0) return null;
    return Math.min(...arr.map(x => Number(x) || 0));
}

function max(arr) {
    if (!Array.isArray(arr) || arr.length === 0) return null;
    return Math.max(...arr.map(x => Number(x) || 0));
}

function add(arr) {
    if (!Array.isArray(arr)) return 0;
    return arr.reduce((sum, x) => sum + (Number(x) || 0), 0);
}

// Aliases for common operations
const filter = select;
const first = arr => Array.isArray(arr) && arr.length > 0 ? arr[0] : null;
const last = arr => Array.isArray(arr) && arr.length > 0 ? arr[arr.length - 1] : null;
const head = first;
const tail = arr => Array.isArray(arr) && arr.length > 1 ? arr.slice(1) : [];

// Export all functions (for Node.js environments)
if (typeof module !== 'undefined' && module.exports) {
    module.exports = {
        map, select, filter, keys, values, length, type, empty,
        reverse, sort, sort_by, group_by, unique, unique_by, flatten,
        has, in_array, contains, startswith, endswith, split, join,
        ltrimstr, rtrimstr, tostring, tonumber, min, max, add,
        first, last, head, tail
    };
}