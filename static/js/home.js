const canvas = document.getElementById('waves');
const ctx = canvas.getContext('2d')

ctx.beginPath();          // "I'm starting a new shape"
ctx.moveTo(x, y);         // put the pen down here (without drawing)
ctx.lineTo(x, y);         // draw a line to here
ctx.lineTo(x, y);         // ...and to here
ctx.closePath();          // draw back to the start, closing the shape
ctx.fillStyle = 'rgb(200, 210, 215)';
ctx.fill();  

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
    ctx.beginPath();
    ctx.moveTo(0, 0);

    for (let y = 0; y <= H; y += 8) {
        const x = W * 0.3 + Math.sin(y / 80) * 40;   // the wavy edge
        ctx.lineTo(x, y);
    }

    ctx.lineTo(0, H);                         // bottom-left corner
    ctx.closePath();
    ctx.fillStyle = 'rgb(212, 219, 223)';
    ctx.fill();
}

draw();