// Retrieving DOM elements
const openPopupBtn = document.getElementById('openPopup');
const closePopupBtn = document.getElementById('closePopup');
const popupOverlay = document.getElementById('popupOverlay');

// Open pop-up function
function openPopup() {
    if (!popupOverlay) return;
    popupOverlay.classList.add('show');
    document.body.style.overflow = 'hidden';
}

// Close pop-up function
function closePopup() {
    if (!popupOverlay) return;
    popupOverlay.classList.remove('show');
    document.body.style.overflow = 'auto';
}

// Events
if (openPopupBtn) openPopupBtn.addEventListener('click', openPopup);
if (closePopupBtn) closePopupBtn.addEventListener('click', closePopup);

// Close the pop-up by clicking on the overlay (outside of the pop-up)
if (popupOverlay) {
    popupOverlay.addEventListener('click', function(e) {
        if (e.target === popupOverlay) {
            closePopup();
        }
    });
}

// Close the pop-up with the Escape key
document.addEventListener('keydown', function(e) {
    if (e.key === 'Escape' && popupOverlay && popupOverlay.classList.contains('show')) {
        closePopup();
    }
});

// Automatically open the pop-up when the game is finished (checkwin or null)
document.addEventListener('DOMContentLoaded', function() {
    const bodyEl = document.body;
    const isOver = bodyEl.getAttribute('data-game-over') === 'true';
    const message = bodyEl.getAttribute('data-message') || '';
    if (isOver) {
        // Inject the victory/equality message into the pop-up if a container exists
        const headerTitle = document.querySelector('#popupOverlay .popup-header h2');
        if (headerTitle && message) {
            headerTitle.textContent = message;
        }
        openPopup();
    }
});
