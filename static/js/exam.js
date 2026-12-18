const timer = document.querySelector('.timer');

if (timer) {
    const ends = Number(timer.dataset.ends);
    const two = (n) => String(n).padStart(2, '0');

    function tick() {
        const left = Math.max(0, ends - Date.now());
        const s = Math.floor(left / 1000);
        timer.textContent = `${two(Math.floor(s / 3600))}:${two(Math.floor(s / 60) % 60)}:${two(s % 60)}`;
        timer.classList.toggle('low', left < 5 * 60 * 1000);
        if (left === 0) {
            window.location.reload();
            return;
        }
        setTimeout(tick, 1000);
    }

    tick();
}
