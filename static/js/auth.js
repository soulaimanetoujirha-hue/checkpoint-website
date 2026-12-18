setTimeout(() => document.body.classList.add('ready'), 1200);

const form = document.querySelector('.auth');
let leaving = false;

form.addEventListener('submit', (event) => {
    if (leaving) return;
    event.preventDefault();
    leaving = true;
    document.body.classList.remove('ready');
    animateCover(1, 900);
    setTimeout(() => form.submit(), 900);
});
