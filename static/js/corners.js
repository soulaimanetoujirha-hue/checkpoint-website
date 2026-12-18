(() => {
    const canvas = document.getElementById('corners');
    const ctx = canvas.getContext('2d');

    const colors = [
        [22, 31, 40], [36, 47, 58], [55, 68, 80], [80, 95, 107], [112, 127, 138],
        [147, 160, 169], [181, 192, 199], [212, 219, 223], [236, 240, 242],
    ];
    const glow = [245, 166, 35];

    const corners = [
        { side: 1, reachX: 0.56, reachY: 0.46, phase: 2.1, bump: 1.9 },
    ];

    let W, H;
    let shown = 0;
    let startAt = null;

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

    const ease = (p) => 1 - Math.pow(1 - p, 3);

    function layer(c, k, t, away) {
        const scale = 1 - k * 0.085;
        const ox = c.side < 0 ? 0 : W;
        const steps = 60;
        ctx.beginPath();
        ctx.moveTo(ox, H + 40);
        for (let s = 0; s <= steps; s++) {
            const a = -0.08 + (s / steps) * (Math.PI / 2 + 0.16);
            const cloth =
                1 +
                Math.sin(a * 2.4 + c.bump + k * 0.32) * 0.16 +
                Math.sin(a * 3.4 + t * 0.45 + k * 0.75 + c.phase) * 0.06 +
                Math.sin(a * 6 - t * 0.6 + k * 0.7 + c.phase) * 0.02 +
                Math.sin(a * 1.6 + t * 0.25 - k * 0.3) * 0.035;
            const r = scale * cloth;
            const x = ox - c.side * Math.sin(a) * c.reachX * W * r;
            const y = H - Math.cos(a) * c.reachY * H * r;
            ctx.lineTo(x + c.side * away * W * 0.75, y + away * H * 0.35);
        }
        ctx.lineTo(ox + c.side * away * W * 0.75, H + 40);
        ctx.closePath();
    }

    function draw(now) {
        const t = now / 1000;
        if (document.body.classList.contains('ready')) {
            if (startAt === null) startAt = now;
            shown = ease(Math.min(1, (now - startAt) / 1600));
        }
        const scroll = Math.min(1, window.scrollY / window.innerHeight);
        const away = Math.max(1 - shown, scroll);

        ctx.clearRect(0, 0, W, H);
        if (away < 1) {
            corners.forEach((c) => {
                for (let k = 0; k < colors.length; k++) {
                    const pulse = (Math.sin(t * 0.9 - k * 0.7 + c.phase) + 1) / 2;
                    const warm = Math.pow(pulse, 6) * 0.22;
                    const light = 0.94 + pulse * 0.1;
                    const col = colors[k].map((v, j) => Math.round(Math.min(255, (v * (1 - warm) + glow[j] * warm) * light)));

                    layer(c, k, t, away);
                    ctx.fillStyle = `rgb(${col[0]}, ${col[1]}, ${col[2]})`;
                    ctx.shadowColor = 'rgba(0, 0, 0, 0.45)';
                    ctx.shadowBlur = 26;
                    ctx.shadowOffsetX = -c.side * 8;
                    ctx.shadowOffsetY = -8;
                    ctx.fill();
                }
            });
        }
        requestAnimationFrame(draw);
    }

    requestAnimationFrame(draw);
})();
