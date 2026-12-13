// Written by TestQmlViews (games/ghost/views_test.go). Do not edit.
.pragma library

var views = {
    "fresh": {"lang":"en","mode":"tablet","level":2,"marks":[0,0],"ghost":"GHOST","round":1,"turn":0,"first":0,"row":"","doubt":false,"last":null,"over":false,"winner":-1,"alpha":"abcdefghijklmnopqrstuvwxyz","maxRow":20,"minWord":4},
    "play": {"lang":"en","mode":"tablet","level":2,"marks":[1,2],"ghost":"GHOST","round":4,"turn":0,"first":1,"row":"tab","doubt":false,"last":{"loser":1,"why":"failed","row":"taq","word":""},"over":false,"winner":-1,"alpha":"abcdefghijklmnopqrstuvwxyz","maxRow":20,"minWord":4},
    "doubted": {"lang":"en","mode":"tablet","level":2,"marks":[1,2],"ghost":"GHOST","round":4,"turn":0,"first":1,"row":"tabq","doubt":true,"last":{"loser":1,"why":"failed","row":"taq","word":""},"over":false,"winner":-1,"alpha":"abcdefghijklmnopqrstuvwxyz","maxRow":20,"minWord":4},
    "waiting": {"lang":"en","mode":"tablet","level":2,"marks":[2,2],"ghost":"GHOST","round":5,"turn":1,"first":0,"row":"ta","doubt":true,"last":{"loser":0,"why":"failed","row":"tabq","word":""},"over":false,"winner":-1,"alpha":"abcdefghijklmnopqrstuvwxyz","maxRow":20,"minWord":4},
    "two": {"lang":"de","mode":"two","level":0,"marks":[1,0],"ghost":"GEIST","round":2,"turn":1,"first":0,"row":"han","doubt":false,"last":{"loser":0,"why":"none","row":"","word":""},"over":false,"winner":-1,"alpha":"abcdefghijklmnopqrstuvwxyzäöüß","maxRow":20,"minWord":4},
    "end": {"lang":"en","mode":"tablet","level":1,"marks":[0,5],"ghost":"GHOST","round":5,"turn":-1,"first":0,"row":"dogs","doubt":false,"last":{"loser":1,"why":"word","row":"dogs","word":"dogs"},"over":true,"winner":0,"alpha":"abcdefghijklmnopqrstuvwxyz","maxRow":20,"minWord":4},
    "loss": {"lang":"en","mode":"tablet","level":3,"marks":[5,0],"ghost":"GHOST","round":5,"turn":-1,"first":1,"row":"cats","doubt":false,"last":{"loser":0,"why":"word","row":"cats","word":"cats"},"over":true,"winner":1,"alpha":"abcdefghijklmnopqrstuvwxyz","maxRow":20,"minWord":4},
}
