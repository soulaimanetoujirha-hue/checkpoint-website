const cards = document.querySelectorAll('.exercisesCard');

function showProgress(isSolved) {
    cards.forEach((card) => {
        const names = card.dataset.names ? card.dataset.names.split(',') : [];
        const solved = names.filter(isSolved).length;
        const percent = names.length ? Math.round(solved * 100 / names.length) : 0;
        card.querySelector('.pc-percent').textContent = percent + '%';
        card.querySelectorAll('.exerciseName').forEach((li) => {
            li.classList.toggle('done', isSolved(li.dataset.name));
        });
    });
}

showProgress((name) => !!localStorage.getItem('solved:' + name));
fetch('/api/progress')
    .then((r) => r.json())
    .then((data) => {
        if (data.user) showProgress((name) => data.solved.includes(name));
    })
    .catch(() => {});

function target(){
    return window.scrollY / window.innerHeight;
}

let current = target();
let running = false;
let wanted = null;
function draw(){
    cards.forEach((card, i) =>{
        const d = i - current;
        card.style.setProperty('--d', d);
        const a = Math.abs(d);
        card.style.setProperty('--a', a);
        const z = Math.round(100- a*10);
        card.style.setProperty('--z', z);
        const x = Math.sin(d * 0.9) * 26 + d*5;
        card.style.setProperty('--x', x);
        const y = d * 34
        card.style.setProperty('--y', y);
        const tilt = Math.sin(d * 0.9) * -10;
        card.style.setProperty('--tilt', tilt);
    })
}
cards.forEach((card, i) => {
    card.addEventListener('click', (event) => {
        event.stopPropagation();
        const middle = Math.round(target());

        if (i === middle) {
            closeAll();
            card.classList.add('is-active');
        } else {
            goTo(i);
        }
    });
});
function tick(){
    current += (target() - current) * 0.1;
    if (Math.abs(target() - current) < 0.001) {
        current = target();
        running = false;
        wanted = null;
    } else {
        requestAnimationFrame(tick);
    }

    draw();
}
function goTo(i) {
    i = Math.max(0, Math.min(cards.length - 1, i));
    wanted = i;
    window.scrollTo({ top: i * window.innerHeight, behavior: 'smooth' });
}

function closeAll() {
    cards.forEach((card) => card.classList.remove('is-active'));
}
document.addEventListener('click', closeAll);

document.addEventListener('keydown', (event) => {
    const middle = wanted ?? Math.round(target());

    if (event.key === 'Escape') {
        closeAll();
    } else if (event.key === 'ArrowDown') {
        event.preventDefault();
        goTo(middle + 1);
    } else if (event.key === 'ArrowUp') {
        event.preventDefault();
        goTo(middle - 1);
    } else if (event.key === 'Enter') {
        closeAll();
        cards[middle].classList.add('is-active');
    }
});
window.addEventListener('scroll', () => {
    closeAll();
    if(!running){
        running = true;
        requestAnimationFrame(tick);
    }
});
draw();

setTimeout(() => document.body.classList.add('ready'), 1800);

const exitTime = 1300;
const arrows = document.querySelectorAll('.pc-open');

arrows.forEach((arrow) => {
    arrow.addEventListener('click', (event) => {
        event.preventDefault();
        document.body.classList.remove('ready');
        animateCover(1, exitTime);
        setTimeout(() => {
            window.location.href = arrow.href;
        }, exitTime);
    });
});
