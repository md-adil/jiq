// Utility functions for jiq JavaScript evaluations

// Array utilities
function head(arr, n = 1) {
    if (!Array.isArray(arr)) return null;
    return arr.slice(0, n);
}

function tail(arr, n = 1) {
    if (!Array.isArray(arr)) return null;
    return arr.slice(-n);
}

function first(arr) {
    if (!Array.isArray(arr) || arr.length === 0) return null;
    return arr[0];
}

function last(arr) {
    if (!Array.isArray(arr) || arr.length === 0) return null;
    return arr[arr.length - 1];
}

function unique(arr) {
    if (!Array.isArray(arr)) return arr;
    return [...new Set(arr)];
}

function flatten(arr, depth = 1) {
    if (!Array.isArray(arr)) return arr;
    return arr.flat(depth);
}

function chunk(arr, size) {
    if (!Array.isArray(arr)) return arr;
    const chunks = [];
    for (let i = 0; i < arr.length; i += size) {
        chunks.push(arr.slice(i, i + size));
    }
    return chunks;
}

// Object utilities
function pick(obj, keys) {
    if (typeof obj !== 'object' || obj === null) return obj;
    const result = {};
    keys.forEach(key => {
        if (key in obj) {
            result[key] = obj[key];
        }
    });
    return result;
}

function omit(obj, keys) {
    if (typeof obj !== 'object' || obj === null) return obj;
    const result = { ...obj };
    keys.forEach(key => {
        delete result[key];
    });
    return result;
}

function groupBy(arr, keyFn) {
    if (!Array.isArray(arr)) return arr;
    return arr.reduce((groups, item) => {
        const key = typeof keyFn === 'function' ? keyFn(item) : item[keyFn];
        (groups[key] = groups[key] || []).push(item);
        return groups;
    }, {});
}

function sortBy(arr, keyFn) {
    if (!Array.isArray(arr)) return arr;
    return [...arr].sort((a, b) => {
        const aVal = typeof keyFn === 'function' ? keyFn(a) : a[keyFn];
        const bVal = typeof keyFn === 'function' ? keyFn(b) : b[keyFn];

        if (aVal < bVal) return -1;
        if (aVal > bVal) return 1;
        return 0;
    });
}

// String utilities
function titleCase(str) {
    if (typeof str !== 'string') return str;
    return str.replace(/\w\S*/g, (txt) =>
        txt.charAt(0).toUpperCase() + txt.substr(1).toLowerCase()
    );
}

function camelCase(str) {
    if (typeof str !== 'string') return str;
    return str.replace(/[-_\s]+(.)?/g, (_, c) => c ? c.toUpperCase() : '');
}

function kebabCase(str) {
    if (typeof str !== 'string') return str;
    return str.replace(/([a-z])([A-Z])/g, '$1-$2')
              .replace(/[\s_]+/g, '-')
              .toLowerCase();
}

function snakeCase(str) {
    if (typeof str !== 'string') return str;
    return str.replace(/([a-z])([A-Z])/g, '$1_$2')
              .replace(/[\s-]+/g, '_')
              .toLowerCase();
}

// Math utilities
function sum(arr) {
    if (!Array.isArray(arr)) return 0;
    return arr.reduce((total, num) => total + (Number(num) || 0), 0);
}

function avg(arr) {
    if (!Array.isArray(arr) || arr.length === 0) return 0;
    return sum(arr) / arr.length;
}

function min(arr) {
    if (!Array.isArray(arr) || arr.length === 0) return null;
    return Math.min(...arr.map(x => Number(x) || 0));
}

function max(arr) {
    if (!Array.isArray(arr) || arr.length === 0) return null;
    return Math.max(...arr.map(x => Number(x) || 0));
}

// Date utilities
function formatDate(date, format = 'YYYY-MM-DD') {
    if (!(date instanceof Date)) {
        date = new Date(date);
    }
    if (isNaN(date)) return null;

    const year = date.getFullYear();
    const month = String(date.getMonth() + 1).padStart(2, '0');
    const day = String(date.getDate()).padStart(2, '0');
    const hours = String(date.getHours()).padStart(2, '0');
    const minutes = String(date.getMinutes()).padStart(2, '0');
    const seconds = String(date.getSeconds()).padStart(2, '0');

    return format
        .replace('YYYY', year)
        .replace('MM', month)
        .replace('DD', day)
        .replace('HH', hours)
        .replace('mm', minutes)
        .replace('ss', seconds);
}

function parseDate(str) {
    const date = new Date(str);
    return isNaN(date) ? null : date;
}

// Export all utilities (for Node.js environments)
if (typeof module !== 'undefined' && module.exports) {
    module.exports = {
        head, tail, first, last, unique, flatten, chunk,
        pick, omit, groupBy, sortBy,
        titleCase, camelCase, kebabCase, snakeCase,
        sum, avg, min, max,
        formatDate, parseDate
    };
}