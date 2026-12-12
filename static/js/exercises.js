const cards = document.querySelectorAll('.exercisesCard');

function target(){
    return window.scrollY / window.innerHeight;
}

let current = target();
let running = false;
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
            window.scrollTo({ top: i * window.innerHeight, behavior: 'smooth' });
        }
    });
});
function tick(){
    current += (target() - current) * 0.1;
    if (Math.abs(target() - current) < 0.001) {
        current = target();
        running = false;
    } else {
        requestAnimationFrame(tick);
    }

    draw();
}
function closeAll() {
    cards.forEach((card) => card.classList.remove('is-active'));
}
document.addEventListener('click', closeAll);

document.addEventListener('keydown', (event) => {
    if (event.key === 'Escape') closeAll();
});
window.addEventListener('scroll', () => {
    closeAll();
    if(!running){
        running = true;
        requestAnimationFrame(tick);
    }
});
draw();