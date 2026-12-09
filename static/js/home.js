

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


const lines = [
  { el: document.getElementById("typed-text1"), text: "Checkpoint" },
  { el: document.getElementById("typed-text2"), text: "website" },
];
const typingSpeed = 90;
const deletingSpeed = 50;
const pauseAfterType = 1200;

let line = 0;          // which line we are on (0 or 1)
let char = 0;          // how many letters are shown on that line
let isDeleting = false;

function typeLoop() {
  const current = lines[line];
  let delay = isDeleting ? deletingSpeed : typingSpeed;

  if (!isDeleting) {
    char++;
    current.el.textContent = current.text.slice(0, char);

    if (char === current.text.length) {        // finished this line
      if (line < lines.length - 1) {           // there is a next line
        line++;
        char = 0;
        delay = 300;
      } else {                                 // last line done: wait, then delete
        isDeleting = true;
        delay = pauseAfterType;
      }
    }
  } else {
    char--;
    current.el.textContent = current.text.slice(0, char);

    if (char === 0) {                          // this line is empty
      if (line > 0) {                          // go back up to the line before
        line--;
        char = lines[line].text.length;
      } else {                                 // everything deleted: start again
        isDeleting = false;
        delay = 300;
      }
    }
  }

  setTimeout(typeLoop, delay);
}

typeLoop();