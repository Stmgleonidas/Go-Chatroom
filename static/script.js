let socket = null;
let myUsername = "";
let onlineUsers = [];

const output = document.getElementById("output");
const input = document.getElementById("terminal-input");
const status = document.getElementById("connection-status");
const promptText = document.querySelector(".prompt");

function printToScreen(text, className = "") {
    const entry = document.createElement("div");
    entry.className = `log-entry ${className}`;
    entry.textContent = text;
    output.appendChild(entry);
    output.scrollTop = output.scrollHeight;
}

function connect(username) {
    myUsername = username;
    const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:';
    socket = new WebSocket(`${protocol}//${window.location.host}/ws?username=${encodeURIComponent(username)}`);

    socket.onopen = () => {
        status.innerText = "STATUS: ONLINE";
        status.className = "connected";
        promptText.innerText = `${username}@chat:~$`;
        printToScreen("[SYSTEM] Connection established.", "system");
    };

    socket.onmessage = (event) => {
        const msg = JSON.parse(event.data);
    
        if (msg.username === "SYSTEM" && msg.content === "ERROR: Username taken") {
            printToScreen("[ERROR] That username is already in use.", "error");
            socket.close();
            return;
        }
        if (msg.username === "SYSTEM" && msg.content.startsWith("ONLINE USERS:")) {
            onlineUsers = msg.content.replace("ONLINE USERS: ", "").split(", ");
            return;
        }
        const prefix = (msg.username === myUsername) ? "> " : `[${msg.username}]: `;
        printToScreen(`${prefix}${msg.content}`, (msg.username === myUsername) ? "mine" : "others");
    };

    socket.onclose = () => {
        if (status.innerText !== "STATUS: ONLINE") return;

        status.innerText = "STATUS: OFFLINE";
        status.className = "disconnected";
        promptText.innerText = "guest@chat:~$";
        printToScreen("[SYSTEM] Connection lost.", "error");
        socket = null;
    };
}

input.addEventListener("keydown", function(e) {
    if (e.key !== "Enter") return;
    
    const val = this.value.trim();
    if (!val) return;

    if (!socket) {
        if (val.toLowerCase().startsWith("user")) {
            const match = val.match(/^user\s+<(.+)>/i);
            
            if (match && match[1]) {
                connect(match[1]);
            } else {
                printToScreen("[ERROR] Format required: user <username>", "error");
            }
        } else {
            printToScreen("[ERROR] Not connected. Type: user <name>", "error");
        }
    } else {
        if (val === "/users") {
            printToScreen(`[SYSTEM] Users: ${onlineUsers.join(", ")}`, "system");
        } else if (val === "/clear") {
            output.innerHTML = "";
        } else {
            socket.send(JSON.stringify({ content: val }));
        }
    }
    this.value = "";
});

// Force focus
document.body.addEventListener("click", () => input.focus());