let MyStack = function() {
    this.q1 = [];
}

MyStack.prototype.push = function(x) {
    this.q1.push(x);
}

MyStack.prototype.pop = function() {
    if (this.q1.length == 0) {
        return null;
    } else {
        this.q1.pop();
        return 1;
    } 
}

MyStack.prototype.top = function() {
    if((this.q1.length) == 0) {
        return 0;
    } else {
        return this.q1[this.q1.length -1];
    }

}

MyStack.prototype.empty = function() {
    if (this.q1.length == 0){
        return true
    } else {
        return false;
    }
}


//to run this in local

var obj = new MyStack(); 

obj.push(10);
obj.push(20)
obj.push(30);

obj.pop()
console.log("Top",obj.top());



