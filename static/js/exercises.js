const cards = document.querySelectorAll('.exercisesCard');

function update(){
  const scrolled = window.scrollY / window.innerHeight;
    cards.forEach((card, i) =>{
        const d = i - scrolled;
        card.style.setProperty('--d', d);
        const a = Math.abs(d);
        card.style.setProperty('--a', a);
        const z = Math.round(100- a*10);
        card.style.setProperty('--z', z);
    })
}


window.addEventListener('scroll', update);
update();