import express from "express";

const app = express();

app.use(express.json());

const items = [
    {name : "bag" , price :10000},
    {name : "shoe" , price :20000},
    {name : "watch" , price :30000},
]

const port = 3001;

app.get("/items", (req, res) => {
    res.send(items)
})

app.post("/items",(req, res) => {
    const item = req.body;
    items.push(item);
    res.send("item added")
})

app.get("/items/:id", (req, res)=>{
    const id = parseInt(req.params.id);
    const item = items[id]
    if(!item){
        return res.send("item not found")
    }
    res.send(item)
})

app.listen(port, () => {
    console.log(`Example app listening on port ${port}`)
})