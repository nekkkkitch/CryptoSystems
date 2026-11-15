import './style.css';
import './app.css';

import { SetPublic } from '../wailsjs/go/app/App';
import { SetText } from '../wailsjs/go/app/App';
import { TransmutateText } from '../wailsjs/go/app/App';
import { GetD } from '../wailsjs/go/app/App';
import { GetText } from '../wailsjs/go/app/App';


let p = document.getElementById("input-p")
let inputText = document.getElementById("input-text")
let c1 = document.getElementById("input-c1")
let c2 = document.getElementById("input-c2")
let d1 = document.getElementById("input-d1")
let d2 = document.getElementById("input-d2")
let text = document.getElementById("text")


window.setPublic = function(){
    try {
        SetPublic(Number(p.value))
    }catch(err){
        console.error(err)
    }
}

window.setText = function(){
    try {
        SetText(inputText.value)
    }catch(err){
        console.error(err)
    }
    setTimeout(() => getText(), 100)
    
}

window.setC1 = function(){
    try {
        GetD(Number(c1.value)).then((result) => {
            console.log(result)
            d1.value = result
        })
    }catch(err){
        console.error(err)
    }
}

window.setC2 = function(){
    try {
        GetD(Number(c2.value)).then((result) => {
            console.log(result)
            d2.value = result
        })
    }catch(err){
        console.error(err)
    }
}

window.x1 = function(){
    try {
        TransmutateText(Number(c1.value))
    }catch(err){
        console.error(err)
    }
    setTimeout(() => getText(), 100)
}
window.x2 = function(){
    try {
        TransmutateText(Number(c2.value))
    }catch(err){
        console.error(err)
    }
    setTimeout(() => getText(), 100)
}
window.x3 = function(){
    try {
        TransmutateText(Number(d1.value))
    }catch(err){
        console.error(err)
    }
    setTimeout(() => getText(), 100)
}
window.x4 = function(){
    try {
        TransmutateText(Number(d2.value))
        
    }catch(err){
        console.error(err)
    }
    setTimeout(() => getText(), 100)
}

function getText(){
    try{
        GetText().then((result) => {
            console.log(result)
            text.innerHTML = "Current text: " + result
        })
    }catch(err){
        console.error(err)
    }
}