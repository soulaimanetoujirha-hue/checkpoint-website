setTimeout(() => document.body.classList.add('ready'), 150);

document.querySelectorAll('.track, .back').forEach((link) => {
    link.addEventListener('click', (event) => {
        event.preventDefault();
        link.classList.add('chosen');
        document.body.classList.remove('ready');
        document.body.classList.add('leaving');
        setTimeout(() => {
            window.location.href = link.href;
        }, 900);
    });
});
