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

window.addEventListener('scroll', () => {
    if(!running){
        running = true;
        requestAnimationFrame(tick);
    }
});
draw();