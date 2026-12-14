setTimeout(() => document.body.classList.add('ready'), 1500);

const start = document.querySelector('.start');

start.addEventListener('click', (event) => {
    event.preventDefault();
    document.body.classList.remove('ready');
    animateCover(1, 1300);
    setTimeout(() => {
        window.location.href = start.href;
    }, 1300);
});
