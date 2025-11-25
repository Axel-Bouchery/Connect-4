const audio = document.getElementById('background-music');
const playPauseBtn = document.getElementById('play-pause-btn');
const audioIcon = document.getElementById('audio-icon');
const audioMuteIcon = document.getElementById('audio-mute-icon');

// Fonction pour mettre à jour l'icône du bouton
function updateButtonIcon() {
    if (audio.paused) {
        audioIcon.style.display = 'none';
        audioMuteIcon.style.display = 'block';
    } else {
        audioIcon.style.display = 'block';
        audioMuteIcon.style.display = 'none';
    }
}

// Gestion du clic sur le bouton play/pause
if (playPauseBtn) {
    playPauseBtn.addEventListener('click', function() {
        if (audio.paused) {
            audio.play();
        } else {
            audio.pause();
        }
        updateButtonIcon();
    });
}

// Mise à jour de l'icône lors des changements d'état de l'audio
audio.addEventListener('play', updateButtonIcon);
audio.addEventListener('pause', updateButtonIcon);

window.addEventListener('beforeunload', function() {
    if (!audio.paused) {
        localStorage.setItem('audioPlaying', 'true');
        localStorage.setItem('audioTime', audio.currentTime);
    } else {
        localStorage.setItem('audioPlaying', 'false');
    }
});

window.addEventListener('load', function() {
    if (localStorage.getItem('audioPlaying') === 'true') {
        audio.currentTime = parseFloat(localStorage.getItem('audioTime')) || 0;
        audio.play();
    }
    updateButtonIcon();
});
