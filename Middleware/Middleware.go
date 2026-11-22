package Middleware

/*
	Handles processing of requests from the consumer before sending to the backend

	Will validate request coming in using hashcode before determining routing key and where the request needs to go in the backend and what needs to happen (What is the nature of the request, who is it coming from, do they have auth to do wanted action)
*/

// TODO: Need to determine what to send to the backend application after validation (Paying a balance, Getting money deposited into account, etc and then routing that request to be processed)

// TODO: Receive processing from the backend and send back to consumer
