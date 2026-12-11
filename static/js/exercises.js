const cards = document.querySelectorAll('.exercisesCard');

window.addEventListener('scroll', () => {
    const scrolled = window.scrollY / window.innerHeight;
    cards.forEach((card, i) =>{
        const x = scrolled - i
        const gone = Math.max(0, Math.min(1, x));
        card.style.setProperty('--gone', gone);
    })
});