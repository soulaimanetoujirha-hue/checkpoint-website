(() => {
    const canvas = document.getElementById('waves');
    const ctx = canvas.getContext('2d');

    const colors = [
        [236, 240, 242], [212, 219, 223], [181, 192, 199], [147, 160, 169],
        [112, 127, 138], [ 80,  95, 107], [ 55,  68,  80], [ 36,  47,  58], [ 22, 31, 40],
    ];
    const glow = [245, 166, 35];

    let W, H;

    let cover = 1;
    let coverFrom = 1, coverTo = 1, coverStart = 0, coverTime = 1;

    function animateCover(to, ms) {
        coverFrom = cover;
        coverTo = to;
        coverStart = performance.now();
        coverTime = ms;
    }

    const ease = (p) => p < 0.5 ? 4 * p * p * p : 1 - Math.pow(-2 * p + 2, 3) / 2;


    function resize() {
        const dpr = Math.min(window.devicePixelRatio || 1, 2);
        W = canvas.clientWidth;
        H = canvas.clientHeight;
        canvas.width = W * dpr;
        canvas.height = H * dpr;
        ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    }

    window.addEventListener('resize', resize);
    resize();

    function edge(i, y, t) {
        const k = y / H;
        const wave =
            Math.sin(k * 5.2 + t * 0.35 + i * 0.55) * 0.04 +
            Math.sin(k * 11 - t * 0.22 + i * 0.9) * 0.014 +
            Math.sin(k * 2.1 + t * 0.15 - i * 0.3) * 0.028 +
            Math.sin(k * 7 - t * 0.20 + i * 0.33) * 0.010 +
            Math.sin(k * 1.1 + t * 0.10 - i * 0.13) * 0.05;
        const rest = 0.07 + i * 0.058;
        return (rest + (1.25 - rest) * cover + wave) * W;
    }

    function draw(now) {
        const t = now / 1000;

        if (coverStart) {
            const p = Math.min(1, (now - coverStart) / coverTime);
            cover = coverFrom + (coverTo - coverFrom) * ease(p);
            if (p === 1) coverStart = 0;
        }

        ctx.clearRect(0, 0, W, H);

        for (let i = colors.length - 1; i >= 0; i--) {
            const pulse = (Math.sin(t * 0.9 - i * 0.7) + 1) / 2;
            const calm = 1 - Math.min(1, cover);
            const warm = Math.pow(pulse, 6) * 0.22 * calm;
            const light = 1 + (pulse * 0.1 - 0.06) * calm;
            const c = colors[i].map((v, j) => Math.round(Math.min(255, (v * (1 - warm) + glow[j] * warm) * light)));

            ctx.beginPath();
            ctx.moveTo(-20, -20);
            for (let y = -20; y <= H + 20; y += 8) {
                ctx.lineTo(edge(i, y, t), y);
            }
            ctx.lineTo(-20, H + 20);
            ctx.closePath();

            ctx.fillStyle = `rgb(${c[0]}, ${c[1]}, ${c[2]})`;
            ctx.shadowColor = 'rgba(0, 0, 0, 0.45)';
            ctx.shadowBlur = 28;
            ctx.shadowOffsetX = 10;
            ctx.fill();
        }

        requestAnimationFrame(draw);
    }

    requestAnimationFrame(draw);
    animateCover(0, 2200);

    window.animateCover = animateCover;
})();
