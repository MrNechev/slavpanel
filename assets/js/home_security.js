function streamVideo() {
    const videoElement = document.getElementById('videoStream');
    
    // Request access to the camera
    navigator.mediaDevices.getUserMedia({ video: true })
        .then((stream) => {
            videoElement.srcObject = stream; // Set the video element to display the stream
        })
        .catch((error) => {
            console.error('Error accessing the camera:', error);
            alert('Unable to access camera');
        });
}

// Start video streaming when the page loads
document.addEventListener('DOMContentLoaded', streamVideo);