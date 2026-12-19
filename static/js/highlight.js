(() => {
    const goKeywords = new Set('break case chan const continue default defer else fallthrough for func go goto if import interface map package range return select struct switch type var'.split(' '));
    const goBuiltins = new Set('bool byte complex64 complex128 error float32 float64 int int8 int16 int32 int64 rune string uint uint8 uint16 uint32 uint64 uintptr any true false nil iota append cap close copy delete len make new panic print println recover'.split(' '));
    const jsKeywords = new Set('async await break case catch class const continue debugger default delete do else export extends finally for from function if import in instanceof let new of return static super switch this throw try typeof var void while yield'.split(' '));
    const jsBuiltins = new Set('true false null undefined NaN Infinity console Math Number String Array Object JSON Promise Set Map Symbol BigInt Date Error RegExp Proxy Reflect parseInt parseFloat isNaN setTimeout clearTimeout'.split(' '));
    const token = /(\/\/[^\n]*|\/\*[\s\S]*?(?:\*\/|$))|("(?:[^"\\\n]|\\.)*"?|`[^`]*`?|'(?:[^'\\\n]|\\.)*'?)|(\b\d+(?:\.\d+)?\b)|([A-Za-z_]\w*)(\s*\()?/g;

    const escape = (s) => s.replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;');
    const span = (cls, text) => `<span class="t-${cls}">${escape(text)}</span>`;

    function highlight(src, lang) {
        const keywords = lang === 'js' ? jsKeywords : goKeywords;
        const builtins = lang === 'js' ? jsBuiltins : goBuiltins;
        let out = '';
        let last = 0;
        let m;
        token.lastIndex = 0;
        while ((m = token.exec(src))) {
            const [, comment, text, number, word, call] = m;
            out += escape(src.slice(last, m.index));
            if (comment) out += span('com', comment);
            else if (text) out += span('str', text);
            else if (number) out += span('num', number);
            else if (keywords.has(word)) out += span('kw', word) + escape(call || '');
            else if (builtins.has(word)) out += span('type', word) + escape(call || '');
            else if (call) out += span('fn', word) + escape(call);
            else out += escape(word);
            last = token.lastIndex;
        }
        return out + escape(src.slice(last));
    }

    window.highlight = highlight;
})();
