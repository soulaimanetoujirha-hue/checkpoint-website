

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


const phrases1 = [
  "Checkpoint",
];
const phrases2 = [
  "website",
];
const target1 = document.getElementById("typed-text1");
const target2 = document.getElementById("typed-text2");
const typingSpeed = 90;
const deletingSpeed = 50;
const pauseAfterType = 1200;

let phraseIndex = 0;
let charIndex = 0;
let isDeleting = false;

function typeLoop() {
  const currentPhrase = phrases1[phraseIndex];

  if (isDeleting) {
    charIndex--;
    target1.textContent = currentPhrase.slice(0, charIndex);
  } else {
    charIndex++;
    target1.textContent = currentPhrase.slice(0, charIndex);
  }

  let delay = isDeleting ? deletingSpeed : typingSpeed;

  if (!isDeleting && charIndex === currentPhrase.length) {
    isDeleting = true;
    delay = pauseAfterType;
  } else if (isDeleting && charIndex === 0) {
    isDeleting = false;
    phraseIndex = (phraseIndex + 1) % phrases1.length;
    delay = 300;
  }

  setTimeout(typeLoop, delay);
}
function typeLoop() {
  const currentPhrase = phrases2[phraseIndex];

  if (isDeleting) {
    charIndex--;
    target2.textContent = currentPhrase.slice(0, charIndex);
  } else {
    charIndex++;
    target2.textContent = currentPhrase.slice(0, charIndex);
  }

  let delay = isDeleting ? deletingSpeed : typingSpeed;

  if (!isDeleting && charIndex === currentPhrase.length) {
    isDeleting = true;
    delay = pauseAfterType;
  } else if (isDeleting && charIndex === 0) {
    isDeleting = false;
    phraseIndex = (phraseIndex + 1) % phrases2.length;
    delay = 300;
  }

  setTimeout(typeLoop, delay);
}
typeLoop();
