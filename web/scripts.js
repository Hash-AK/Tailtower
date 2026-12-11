function copyAddress(element){
    console.log("Triggered!")
    var target = document.getElementById(element)
    console.log("target: " + target)
    var copyText = target.innerText
    console.log("CopyText:" + copyText)
    navigator.clipboard.writeText(copyText)
    alert("Copied:" + copyText)
}