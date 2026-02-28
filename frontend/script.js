
const backUrl = "ws://localhost:12345/echo?lang="
var socket


function handleInput() {
    let area = document.getElementById("inputArea")
    if (window.event.key == "[") {   // FIXME: works only for the first time
        console.log("YES")
        area.innerText = area.innerText + "]"
    }
}

function onLanguageSelect() {   // add input hello world placeholders for every language
    let el = document.getElementById("languageSelect")
    let outputArea = document.getElementById("outputArea")
    outputArea.innerText = ""

    let value = el.options[el.selectedIndex].value
    let fullUrl = backUrl + value
    console.log("Full url : " + fullUrl)

    socket = new WebSocket(fullUrl)
    socket.onopen = function(e) {
        console.log("Socket connection established")
    }
}

function runCode() {
    let inputText = document.getElementById("inputArea").value
    let outputArea = document.getElementById("outputArea")
    outputArea.innerText = ""   // .value will break appending 
    socket.send(inputText)

    socket.onmessage = function(event) {  // maybe move socket events to outer global space
        
        console.log("Response message recieved !")

        outputArea.append(event.data.substring(5))
        if (String(event.data).startsWith("ERR")) {
            outputArea.style["color"] = "red"
        } else {
            outputArea.style["color"] = "white"
        }
        
        console.log(event.data)
    }

    socket.onclose = function(event) {
        outputArea.innerText = "= = = CONNETION CLOSED = = ="
        // alert("Connection closed, try refreshing the page")
        console.log("Connection closed")
    }
}