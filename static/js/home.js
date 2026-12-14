const canvas = document.getElementById('waves');
const ctx = canvas.getContext('2d');

const colors = [
    [236, 240, 242], [212, 219, 223], [181, 192, 199], [147, 160, 169],
    [112, 127, 138], [ 80,  95, 107], [ 55,  68,  80], [ 36,  47,  58], [ 22, 31, 40],
];

let W, H;

function resize() {
    W = canvas.clientWidth;     // the size CSS gives it
    H = canvas.clientHeight;
    canvas.width = W;           // the drawing grid gets the same size
    canvas.height = H;
}

window.addEventListener('resize', resize);
resize();

function draw() {
    for (let i = colors.length - 1; i >= 0; i--) {
        ctx.beginPath();
        ctx.moveTo(0, 0);

        for (let y = 0; y <= H; y += 8) {
            const x = W * (0.07 + i * 0.058) + Math.sin(y / 80 + i * 0.55) * 40;
            ctx.lineTo(x, y);
        }

        ctx.lineTo(0, H);                         // bottom-left corner
        ctx.closePath();
        const c = colors[i];
        ctx.fillStyle = `rgb(${c[0]}, ${c[1]}, ${c[2]})`;
        ctx.shadowColor = 'rgba(0, 0, 0, 0.45)';
        ctx.shadowBlur = 28;
        ctx.shadowOffsetX = 10; 
        ctx.fill();
  }
}

draw();