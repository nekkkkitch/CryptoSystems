import './style.css';
import './app.css';

import { SetPublic } from '../wailsjs/go/app/App';
import { SetText } from '../wailsjs/go/app/App';
import { CypherText } from '../wailsjs/go/app/App';
import { DecypherText } from '../wailsjs/go/app/App';
import { GetD } from '../wailsjs/go/app/App';


let q = document.getElementById("input-q")
let p = document.getElementById("input-p")
let b = document.getElementById("input-b")
let k = document.getElementById("input-k")
let c = document.getElementById("input-c")
let d = document.getElementById("input-d")
let inputText = document.getElementById("input-text")
let text = document.getElementById("text")


window.setPublic = function(){
    try {
        SetPublic(Number(q.value)).then((result) => {
            console.log(result)
            p.value = result[0]
            b.value = result[1]
        })
    }catch(err){
        console.error(err)
    }
}

window.setText = function(){
    try {
        SetText(inputText.value)
        text.innerHTML = "Current text: " + inputText.value
    }catch(err){
        console.error(err)
    }
}

window.cypher = function(){
    try {
        CypherText(Number(k.value), Number(d.value)).then((result) => {
            console.log(result)
            text.innerHTML = "Current text: " + result
        })
    }catch(err){
        console.error(err)
    }
}

window.decypher = function(){
    try {
        DecypherText(Number(c.value)).then((result) => {
            console.log(result)
            text.innerHTML = "Current text: " + result
        })
    }catch(err){
        console.error(err)
    }
}

window.getD = function(){
    try {
        GetD(Number(c.value)).then((result) => {
            console.log(result)
            d.value = result
        })
    }catch(err){
        console.error(err)
    }
}

