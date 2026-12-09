

const link  = document.querySelector(".explore");
const arrow = document.querySelector(".explore-arrow");
const cover = document.querySelector(".cover");

link.addEventListener("click", (event) => {
    event.preventDefault();
    arrow.classList.add("squeeze");

    const box = arrow.getBoundingClientRect();
    cover.style.left = box.left + box.width / 2 + "px";
    cover.style.top  = box.top + box.height / 2 + "px";

    setTimeout(() => cover.classList.add("grow"), 400);

    setTimeout(() => {
        window.location.href = "/exercises";
    }, 1100);
});


const phrases = [
  "Checkpoint",
  "website",
];

const target = document.getElementById("typed-text");
const typingSpeed = 90;
const deletingSpeed = 50;
const pauseAfterType = 1200;

let phraseIndex = 0;
let charIndex = 0;
let isDeleting = false;

function typeLoop() {
  const currentPhrase = phrases[phraseIndex];

  if (isDeleting) {
    charIndex--;
    target.textContent = currentPhrase.slice(0, charIndex);
  } else {
    charIndex++;
    target.textContent = currentPhrase.slice(0, charIndex);
  }

  let delay = isDeleting ? deletingSpeed : typingSpeed;

  if (!isDeleting && charIndex === currentPhrase.length) {
    isDeleting = true;
    delay = pauseAfterType;
  } else if (isDeleting && charIndex === 0) {
    isDeleting = false;
    phraseIndex = (phraseIndex + 1) % phrases.length;
    delay = 300;
  }

  setTimeout(typeLoop, delay);
}

typeLoop();
