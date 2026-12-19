history.scrollRestoration = 'manual';
window.scrollTo(0, 0);

const intro = document.querySelector('.intro');
let opened = false;

function showPage() {
    if (opened) return;
    opened = true;
    document.body.classList.add('ready');
    if (intro) {
        intro.classList.add('gone');
        setTimeout(() => intro.remove(), 600);
    }
}

if (intro) {
    const fallback = setTimeout(showPage, 4000);
    intro.addEventListener('playing', () => clearTimeout(fallback));
    intro.addEventListener('ended', showPage);
    intro.addEventListener('error', showPage);
    intro.addEventListener('click', showPage);
    intro.play().catch(showPage);
    if (intro.ended) showPage();
} else {
    setTimeout(showPage, 300);
}

document.querySelectorAll('.hero, .page').forEach((section, i) => {
    const snap = document.createElement('span');
    snap.className = 'snap';
    snap.style.setProperty('--i', i);
    section.parentElement.append(snap);
});

const sections = document.querySelectorAll('.hero, .page');

function stack() {
    const t = window.scrollY / window.innerHeight;
    sections.forEach((section, i) => {
        if (section.classList.contains('stack')) {
            const p = Math.min(1, Math.max(0, t - i));
            section.querySelector('.inner').style.setProperty('--p', p);
        }
    });
}

window.addEventListener('scroll', () => requestAnimationFrame(stack));
stack();

const menuBtn = document.querySelector('.menu-btn');

menuBtn.addEventListener('click', () => {
    document.body.classList.toggle('menu-open');
});

document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') {
        document.body.classList.remove('menu-open');
    }
});

document.querySelectorAll('.leave').forEach((link) => {
    link.addEventListener('click', (event) => {
        event.preventDefault();
        const curtain = document.querySelector('.curtain');
        curtain.style.setProperty('--cx', event.clientX + 'px');
        curtain.style.setProperty('--cy', event.clientY + 'px');
        document.body.classList.add('leaving');
        setTimeout(() => {
            window.location.href = link.href;
        }, 800);
    });
});

function el(tag, className, text) {
    const node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined) node.textContent = text;
    return node;
}

function lineEnds(text) {
    if (text === '') return '(nothing)';
    return text.replace(/\n/g, '$\n');
}

function markSolved(section) {
    section.classList.add('is-solved');
    const count = document.querySelector('.end-count b');
    if (count) {
        count.textContent = document.querySelectorAll('.exercise.is-solved').length;
    }
}

const loggedIn = document.querySelector('.pages').dataset.user !== '';
const progress = loggedIn
    ? fetch('/api/progress').then((r) => r.json()).catch(() => null)
    : Promise.resolve(null);

document.querySelectorAll('.exercise').forEach((section) => {
    const name = section.dataset.name;
    const lang = section.dataset.lang || 'go';
    const tabs = section.querySelectorAll('.tab');
    const files = section.querySelectorAll('.file');
    const code = section.querySelector('.code');
    const hl = section.querySelector('.hl');

    function paint() {
        hl.innerHTML = highlight(code.value, lang) + (code.value.endsWith('\n') ? ' ' : '');
        hl.scrollTop = code.scrollTop;
        hl.scrollLeft = code.scrollLeft;
    }

    code.addEventListener('scroll', () => {
        hl.scrollTop = code.scrollTop;
        hl.scrollLeft = code.scrollLeft;
    });
    const note = section.querySelector('.note');
    const run = section.querySelector('.run');
    const score = section.querySelector('.score');
    const example = section.querySelector('.example');
    const results = section.querySelector('.results');
    const showExample = section.querySelector('.show-example');
    const examID = section.dataset.exam;
    const key = examID ? 'exam:' + examID + ':' + name : 'code:' + name;

    const saved = localStorage.getItem(key);
    if (saved !== null) {
        code.value = saved;
    }
    paint();

    progress.then((data) => {
        if (!data || !data.user || examID) return;
        if (data.code[name] !== undefined) {
            code.value = data.code[name];
            paint();
        }
        if (data.solved.includes(name)) {
            markSolved(section);
        }
    });

    let saveTimer = null;
    function saveToAccount() {
        if (!loggedIn || examID) return;
        clearTimeout(saveTimer);
        saveTimer = setTimeout(() => {
            fetch('/api/code', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name, code: code.value }),
            }).catch(() => {});
        }, 800);
    }

    section.querySelectorAll('.file.go, .subject code.language-go, .subject code.language-js').forEach((block) => {
        block.innerHTML = highlight(block.textContent, lang);
    });
    if (localStorage.getItem('solved:' + name)) {
        markSolved(section);
    }

    tabs.forEach((tab) => {
        tab.addEventListener('click', () => {
            tabs.forEach((t) => t.classList.toggle('is-on', t === tab));
            files.forEach((f) => {
                f.hidden = f.dataset.file !== tab.dataset.tab;
            });
        });
    });

    code.addEventListener('input', () => {
        localStorage.setItem(key, code.value);
        paint();
        saveToAccount();
    });

    code.addEventListener('keydown', (event) => {
        if (event.key === 'Tab') {
            event.preventDefault();
            code.setRangeText('\t', code.selectionStart, code.selectionEnd, 'end');
            localStorage.setItem(key, code.value);
            paint();
        }
        if (event.key === 'Enter' && (event.ctrlKey || event.metaKey)) {
            event.preventDefault();
            runTests();
        }
    });

    section.querySelector('.reset').addEventListener('click', () => {
        code.value = code.defaultValue;
        localStorage.removeItem(key);
        paint();
        saveToAccount();
        note.textContent = 'Back to the starter.';
    });

    showExample.addEventListener('click', () => {
        const toExample = results.hidden === false;
        results.hidden = toExample;
        example.hidden = !toExample;
        showExample.textContent = toExample ? 'show results' : 'show example';
    });

    let lastResult = null;

    section.querySelector('.ask')?.addEventListener('click', () => {
        const file = section.querySelector('.tab[data-tab="code"]').textContent.trim();
        const subject = section.querySelector('.subject').innerText.trim().slice(0, 2500);
        const track = lang === 'js' ? 'JS' : 'Go';
        let prompt = `I'm training for the 01-edu ${track} checkpoint. The exercise is "${name}".\n\n`
            + `Subject:\n${subject}\n\nMy code (${file}):\n\`\`\`${lang}\n${code.value.slice(0, 3000)}\n\`\`\`\n\n`;
        if (lastResult && lastResult.error) {
            prompt += `It does not compile:\n${lastResult.error.slice(0, 800)}\n\n`;
        } else if (lastResult) {
            const failed = lastResult.results.find((r) => !r.pass);
            prompt += `Tests: ${lastResult.passed}/${lastResult.total} passed.\n`;
            if (failed) {
                prompt += `First failing test: ${failed.label.slice(0, 300)}\nExpected:\n${failed.expected.slice(0, 400)}\nMine:\n${failed.got.slice(0, 400)}\n`;
            }
            prompt += '\n';
        }
        if (lang === 'js') {
            prompt += 'The grader calls my function and compares what it returns with the expected value (deep equality).\n\n';
        } else {
            prompt += 'Exam rules: printing must use z01.PrintRune from github.com/01-edu/z01 (no fmt), and only os and z01 can be imported.\n\n';
        }
        prompt += "Please don't give me the full solution. Explain what is wrong and give me a hint so I can fix it myself.";
        window.open('https://claude.ai/new', '_blank', 'noopener');
        navigator.clipboard.writeText(prompt)
            .then(() => {
                const ask = section.querySelector('.ask');
                ask.textContent = 'Copied ✓';
                note.textContent = 'Paste in Claude';
                setTimeout(() => { ask.textContent = 'Ask Claude ↗'; }, 2500);
            })
            .catch(() => { note.textContent = 'Could not copy the question.'; });
    });

    function show(data) {
        lastResult = data;
        results.replaceChildren();
        results.hidden = false;
        example.hidden = true;
        showExample.hidden = false;
        showExample.textContent = 'show example';

        if (data.error) {
            const refused = /not allowed|PrintRune|fmt/.test(data.error);
            score.textContent = refused ? 'refused' : 'does not compile';
            score.className = 'score fail';
            results.append(el('p', 'r-error', refused ? 'Your code was refused:' : 'Your code does not compile:'), el('pre', 'r-pre', data.error));
            return;
        }

        const all = data.passed === data.total;
        score.textContent = all ? 'all tests passed · exit 0' : `${data.passed} / ${data.total} passed`;
        score.className = 'score ' + (all ? 'pass' : 'fail');

        (data.results || []).forEach((r) => {
            const item = el('div', 'result ' + (r.pass ? 'pass' : 'fail'));
            item.append(el('pre', 'r-label', (r.pass ? '✓ ' : '✗ ') + r.label));
            if (!r.pass) {
                const compare = el('div', 'r-compare');
                compare.append(
                    el('p', 'r-title', 'expected'), el('pre', 'r-pre', lineEnds(r.expected)),
                    el('p', 'r-title', 'yours'), el('pre', 'r-pre', lineEnds(r.got)),
                );
                item.append(compare);
            }
            results.append(item);
        });

        if (examID) {
            if (data.examPassed || data.examFinished) {
                section.classList.add('passed');
                score.textContent = data.examFinished ? `exam finished · ${data.score} pts` : `passed · ${data.score} pts · next level…`;
                setTimeout(() => window.location.reload(), 2200);
            }
            return;
        }

        if (all) {
            localStorage.setItem('solved:' + name, '1');
            markSolved(section);
        }
    }

    async function runTests() {
        if (run.disabled) return;
        run.disabled = true;
        note.textContent = 'Running…';
        try {
            const response = await fetch(section.dataset.runUrl || '/run', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json' },
                body: JSON.stringify({ name, code: code.value }),
            });
            if (response.status === 401) {
                note.textContent = 'Log in to run the tests.';
                run.disabled = false;
                return;
            }
            if (response.status === 429) {
                note.textContent = 'Too many runs, wait a little.';
                run.disabled = false;
                return;
            }
            if (!response.ok) throw new Error(response.status);
            show(await response.json());
            note.textContent = '';
        } catch (error) {
            note.textContent = 'Could not reach the server.';
        }
        run.disabled = false;
    }

    run.addEventListener('click', runTests);
});
